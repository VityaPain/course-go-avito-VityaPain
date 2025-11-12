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
	"service-courier/internal/repository"
	"service-courier/internal/usecase/courier"
	"service-courier/pkg/config"
	"service-courier/pkg/db"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
)

var infoLog = log.New(os.Stdout, "", log.LstdFlags)


func main() {
	cfg := config.LoadConfig()

	dbPool, err := db.NewDBPool(cfg)
	if err != nil {
		log.Fatal(err)
	}

	courierRepository := repository.NewCourierRepository(dbPool)
	courierUseCase := courier.NewCourierUseCase(courierRepository)
	courier := handlers.NewCourierController(courierUseCase)

	srv := &http.Server{
		Addr:    ":" + resolvePort(cfg),
		Handler: initRouter(courier),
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

func initRouter(courier *handlers.CourierController) *chi.Mux {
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
