package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"service-courier/internal/handlers"
	courierHandlers "service-courier/internal/handlers/courier"
	deliveryHandlers "service-courier/internal/handlers/delivery"
	courierRepository "service-courier/internal/repository/courier"
	deliveryRepository "service-courier/internal/repository/delivery"
	"service-courier/internal/repository/utils/transaction"
	"service-courier/internal/usecase/courier"
	"service-courier/internal/usecase/delivery"
	"service-courier/pkg/config"
	"service-courier/pkg/db"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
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
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cfg := config.LoadConfig()

	dbPool, err := db.NewDBPool(cfg)
	if err != nil {
		log.Fatal(err)
	}

	transactionManager := transaction.NewManager(dbPool)
	courierRepository := courierRepository.NewCourierRepository(transactionManager)
	courierUseCase := courier.NewCourierUseCase(courierRepository)
	courier := courierHandlers.NewCourierController(courierUseCase)

	go courierUseCase.StartAutoReleaseExpired(ctx, getIntervalFromEnv())

	deliveryRepository := deliveryRepository.NewDeliveryRepository(transactionManager)
	deliveryUseCase := delivery.NewDeliveryUseCase(deliveryRepository, courierRepository, transactionManager)
	delivery := deliveryHandlers.NewDeliveryController(deliveryUseCase)


	srv := &http.Server{
		Addr:    ":" + resolvePort(cfg),
		Handler: initRouter(courier, delivery),
	}

	go gracefulShutdown(srv, dbPool)

    infoLog.Printf("Server started on %s\n", srv.Addr)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("Server start error: %v\n", err)
	}
}

func resolvePort(cfg *config.Config) string {
	var portFlag = flag.String("port", "", "укажите порт")
	flag.Parse()

	if portFlag != nil && *portFlag != "" {
		return *portFlag
	}
	return cfg.Port
}

func initRouter(courier *courierHandlers.CourierController, delivery *deliveryHandlers.DeliveryController) *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.Logger)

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

	return r
}

func gracefulShutdown(srv *http.Server, dbPool *pgxpool.Pool) {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	<-ctx.Done()
	log.Println("Server is shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server shutdown failed: %v\n", err)
	}

	log.Println("Closing database connection pool...")
	dbPool.Close()

	log.Println("Shutting down service")
}
