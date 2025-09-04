package main

import (
	"Portofolio/payment-service/controller"
	"Portofolio/payment-service/repository"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/caarlos0/env/v6"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq" // PostgreSQL driver
)

type Config struct {
	DBHost     string `env:"DB_HOST,required"`
	DBPort     int    `env:"DB_PORT,required"`
	DBUser     string `env:"DB_USER,required"`
	DBPassword string `env:"DB_PASSWORD,required"`
	DBName     string `env:"DB_NAME,required"`
	DBSSLMode  string `env:"DB_SSLMODE" envDefault:"disable"`
	ServerPort int    `env:"SERVER_PORT" envDefault:"8080"`
}

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: Could not find .env file, using environment variables from OS")
	}

	cfg, err := NewConfig()
	if err != nil {
		log.Fatalf("Failed Load COnfig: %v", err)
	}

	db, err := NewDatabse(cfg)
	if err != nil {
		log.Fatalf("Failed Load Database: %v", err)
	}

	ewalletSystem := repository.NewEWalletSystem(db)
	r := controller.SetupRouter(ewalletSystem)

	serverAddress := fmt.Sprintf(":%d", cfg.ServerPort)

	srv := &http.Server{
		Addr:    serverAddress,
		Handler: r,
	}

	go func() {
		log.Printf("Starting server on port %d", cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutdown signal received, starting graceful shutdown...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Closing database connection...")
	if err := db.Close(); err != nil {
		log.Fatalf("Failed to close database: %v", err)
	}

	log.Println("Server exiting gracefully.")
}

func NewConfig() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: Could not find .env file, using environment variables from OS")
	}

	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, fmt.Errorf("failed parsing config: %w", err)
	}

	return cfg, nil
}

func NewDatabse(cfg *Config) (*sql.DB, error) {
	connStr := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName, cfg.DBSSLMode)

	repository.RunMigrationsByQuery(connStr)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}
	// defer db.Close()

	if err := db.Ping(); err != nil {
		return nil, err
	}
	log.Println("Successfully connected to the database.")

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)
	return db, nil
}
