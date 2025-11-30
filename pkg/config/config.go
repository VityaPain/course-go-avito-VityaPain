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
	err := godotenv.Load()
	if err != nil {
		log.Printf("No .env file found or error loading it: %s", err.Error())
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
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
