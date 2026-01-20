package config

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port         string
	DBHost       string
	DBPort       string
	DBUser       string
	DBPassword   string
	DBName       string
	MaxDBConns   int32
	MinDBConns   int32
	MaxConnLife  int
	MaxIdleTime  int
}

func LoadConfig() *Config {
	if _, err := os.Stat(".env"); err == nil {
		if err := godotenv.Load(); err != nil {
			log.Printf("failed to load .env: %v", err)
		}
	} else {
		log.Println(".env not found, using environment variables")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8090"
	}

	dbPort := os.Getenv("POSTGRES_PORT")
	if dbPort == "" {
		dbPort = "5432"
	}

	return &Config{
		Port:        port,
		DBHost:      os.Getenv("POSTGRES_HOST"),
		DBPort:      dbPort,
		DBUser:      os.Getenv("POSTGRES_USER"),
		DBPassword:  os.Getenv("POSTGRES_PASSWORD"),
		DBName:      os.Getenv("POSTGRES_DB"),
		MaxDBConns:  10,
		MinDBConns:  2,
		MaxConnLife: 3600,
		MaxIdleTime: 1800,
	}
}

func (c *Config) Validate() error {
	if c.DBUser == "" {
		return fmt.Errorf("POSTGRES_USER environment variable is required")
	}
	if c.DBName == "" {
		return fmt.Errorf("POSTGRES_DB environment variable is required")
	}
	if c.DBPassword == "" {
		return fmt.Errorf("POSTGRES_PASSWORD environment variable is required")
	}
	return nil
}
