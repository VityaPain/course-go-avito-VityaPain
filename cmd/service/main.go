package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	_ "net/http/pprof"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"service-courier/internal/gateway/orders"
	"service-courier/internal/handlers"
	courierHandlers "service-courier/internal/handlers/courier"
	deliveryHandlers "service-courier/internal/handlers/delivery"
	httpMetrics "service-courier/internal/metrics"
	"service-courier/internal/middleware/logging"
	"service-courier/internal/middleware/metrics"
	ratelimiter "service-courier/internal/middleware/rate_limiter"
	courierRepository "service-courier/internal/repository/courier"
	deliveryRepository "service-courier/internal/repository/delivery"
	cursorRepository "service-courier/internal/repository/utils/cursor"
	"service-courier/internal/repository/utils/transaction"
	"service-courier/internal/usecase/courier"
	"service-courier/internal/usecase/cursor"
	"service-courier/internal/usecase/delivery"
	"service-courier/pkg/config"
	"service-courier/pkg/db"
	orderspb "service-courier/proto/orders"
)

var infoLog = log.New(os.Stdout, "", log.LstdFlags)

func getIntervalFromEnv() time.Duration {
	intervalStr := os.Getenv("COURIER_RELEASE_INTERVAL")
	if intervalStr == "" {
		log.Println("COURIER_RELEASE_INTERVAL not set, using default 10s")
		return 10 * time.Second
	}

	interval, err := time.ParseDuration(intervalStr)
	if err != nil {
		log.Printf("invalid COURIER_RELEASE_INTERVAL '%s', using default 10s", intervalStr)
		return 10 * time.Second
	}

	return interval
}

func main() {
	address := os.Getenv("GRPC_ADRESS")
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect to gRPC server: %v", err)
	}
	defer func() {
		if err := conn.Close(); err != nil {
			log.Printf("Failed to close gRPC connection: %v", err)
		}
	}()

	client := orderspb.NewOrdersServiceClient(conn)
	orderGateway := orders.NewGateway(client)

	zapLogger, _ := zap.NewProduction()
	defer func() {
		if err := zapLogger.Sync(); err != nil {
			log.Printf("failed to sync zap logger: %v", err)
		}
	}()
	logger := &logging.ZapLogger{Logger: zapLogger}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cfg := config.LoadConfig()

	dbPool, err := db.NewDBPool(cfg)
	if err != nil {
		log.Printf("failed to init db pool: %v", err)
		return
	}

	transactionManager := transaction.NewManager(dbPool)
	courierRepository := courierRepository.NewCourierRepository(transactionManager)
	courierUseCase := courier.NewCourierUseCase(courierRepository)
	courier := courierHandlers.NewCourierController(courierUseCase)

	go courierUseCase.StartAutoReleaseExpired(ctx, getIntervalFromEnv())

	deliveryRepository := deliveryRepository.NewDeliveryRepository(transactionManager)
	deliveryUseCase := delivery.NewDeliveryUseCase(deliveryRepository, courierRepository, transactionManager)
	delivery := deliveryHandlers.NewDeliveryController(deliveryUseCase)

	cursorRepository := cursorRepository.NewCursorRepository(dbPool)
	coursorUseCase := cursor.NewCursorUseCase(cursorRepository, orderGateway, deliveryUseCase, time.Duration(5)*time.Hour, "service-order", logger)

	go func() {
		if err := coursorUseCase.Run(ctx); err != nil {
			log.Printf("Cursor use case failed: %v", err)
		}
	}()

	srv := &http.Server{
		Addr:    ":" + resolvePort(cfg),
		Handler: initRouter(courier, delivery, logger),
	}

	infoLog.Printf("Server started on %s\n", srv.Addr)
	serverErr := make(chan error, 1)
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	startPprofServer(serverErr)

	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Printf("Server start error: %v\n", err)
		return
	}

	gracefulShutdown(srv, dbPool, serverErr)
}

func resolvePort(cfg *config.Config) string {
	var portFlag = flag.String("port", "", "укажите порт")
	flag.Parse()

	if portFlag != nil && *portFlag != "" {
		return *portFlag
	}
	return cfg.Port
}

func initRouter(courier *courierHandlers.CourierController, delivery *deliveryHandlers.DeliveryController, logger *logging.ZapLogger) *chi.Mux {
	capacity, err := strconv.Atoi(os.Getenv("RATE_LIMIT_CAPACITY"))
	if err != nil {
		capacity = 10
	}
	refillRate, err := strconv.Atoi(os.Getenv("RATE_LIMIT_REFILL_RATE"))
	if err != nil {
		refillRate = 5
	}
	limiter := ratelimiter.NewTokenBucket(
		capacity,
		refillRate,
	)
	rateLimitCounter := httpMetrics.NewRateLimitCounter(prometheus.DefaultRegisterer)

	r := chi.NewRouter()

	r.Use(metrics.Metrics(httpMetrics.NewHTTPMetrics(prometheus.DefaultRegisterer)))
	r.Use(logging.LoggingMiddleware(logger))
	r.Use(ratelimiter.RateLimitMiddleware(limiter, rateLimitCounter))

	r.Get("/ping", handlers.Ping)
	r.Head("/healthcheck", handlers.HealthCheck)

	r.Get("/couriers", courier.GetMany)

	r.Route("/courier", func(r chi.Router) {
		r.Get("/{id}", courier.Get)
		r.Post("/", courier.Create)
		r.Put("/", courier.Update)
		r.Delete("/{id}", courier.Delete)
	})

	r.Route("/delivery", func(r chi.Router) {
		r.Post("/assign", delivery.AssignCourier)
		r.Post("/unassign", delivery.UnassignCourier)
	})

	r.Handle("/metrics", promhttp.Handler())

	return r
}

func gracefulShutdown(srv *http.Server, dbPool *pgxpool.Pool, serverErr <-chan error) {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	var reason string
	select {
	case <-ctx.Done():
		reason = "signal"
	case err := <-serverErr:
		reason = "server error: " + err.Error()
	}
	log.Printf("Shutdown initiated (%s)", reason)

	log.Println("Shutting down HTTP server...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP server shutdown error: %v", err)
	} else {
		log.Println("HTTP server stopped")
	}

	log.Println("Closing DB pool...")
	dbPool.Close()
	log.Println("DB pool closed")
}

func startPprofServer(errChan chan error) *http.Server {
	server := &http.Server{
		Addr:    ":6060",
		Handler: http.DefaultServeMux,
	}

	go func() {
		log.Println("pprof server started on :6060")
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errChan <- err
		}
	}()

	return server
}
