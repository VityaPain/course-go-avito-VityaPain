package db

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"service-courier/pkg/config"
)

const DEFAULT_DB_PORT = 5432
const MAX_ATTEMPS = 5

func NewDBPool(cfg *config.Config) (*pgxpool.Pool, error) {
	poolConfig, err := pgxpool.ParseConfig("")
	if err != nil {
		return nil, fmt.Errorf("failed to create pgx config: %w", err)
	}

	poolConfig.ConnConfig.Host = cfg.DBHost
	poolConfig.ConnConfig.Port = uint16(DEFAULT_DB_PORT)
	if cfg.DBPort != "" {
		if p, err := strconv.Atoi(cfg.DBPort); err == nil {
			poolConfig.ConnConfig.Port = uint16(p)
		}
	}
	poolConfig.ConnConfig.User = cfg.DBUser
	poolConfig.ConnConfig.Password = cfg.DBPassword
	poolConfig.ConnConfig.Database = cfg.DBName

	poolConfig.MaxConns = cfg.MaxDBConns
	poolConfig.MinConns = cfg.MinDBConns
	poolConfig.MaxConnLifetime = time.Duration(cfg.MaxConnLife) * time.Second
	poolConfig.MaxConnIdleTime = time.Duration(cfg.MaxIdleTime) * time.Second

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	dbPool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("unable to create connection pool: %w", err)
	}

	// Проверка соединения с повторными попытками
	for i := 1; i <= MAX_ATTEMPS; i++ {
		if err = dbPool.Ping(ctx); err == nil {
			log.Println("Database connection established")
			return dbPool, nil
		}
		log.Printf("Database not ready (attempt %d/5): %v", i, err)
		time.Sleep(time.Second)
	}

	return nil, fmt.Errorf("unable to connect to database after %d attempts: %w", MAX_ATTEMPS, err)
}
