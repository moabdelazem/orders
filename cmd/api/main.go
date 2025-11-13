package main

import (
	"log"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
	"github.com/moabdelazem/orders/internal/db"
	"github.com/moabdelazem/orders/internal/repo"
	"github.com/moabdelazem/orders/pkg/env"
	"github.com/moabdelazem/orders/pkg/logger"
	"go.uber.org/zap"
)

func main() {
	godotenv.Load()

	cfg := config{
		port:     env.GetEnv("PORT", "8080"),
		env:      env.GetEnv("ENV", "development"),
		logLevel: env.GetEnv("LOG_LEVEL", "info"),
		db: dbConfig{
			host:     env.GetEnv("DB_HOST", "localhost"),
			port:     env.GetEnv("DB_PORT", "5432"),
			user:     env.GetEnv("DB_USER", "orders_user"),
			password: env.GetEnv("DB_PASSWORD", "orders_password"),
			dbName:   env.GetEnv("DB_NAME", "orders_db"),
			sslMode:  env.GetEnv("DB_SSLMODE", "disable"),
		},
		cors: corsConfig{
			allowedOrigins: strings.Split(env.GetEnv("CORS_ALLOWED_ORIGINS", "*"), ","),
		},
	}

	var zapLogger *zap.Logger
	var err error

	if cfg.env == "development" {
		zapLogger, err = logger.NewDevelopment()
	} else {
		zapLogger, err = logger.New(cfg.logLevel)
	}

	if err != nil {
		log.Fatal("Failed to initialize logger:", err)
	}
	defer zapLogger.Sync()

	// Initialize database
	dbCfg := db.Config{
		Host:     cfg.db.host,
		Port:     cfg.db.port,
		User:     cfg.db.user,
		Password: cfg.db.password,
		DBName:   cfg.db.dbName,
		SSLMode:  cfg.db.sslMode,
	}

	database, err := db.New(dbCfg)
	if err != nil {
		zapLogger.Fatal("Failed to connect to database", zap.Error(err))
	}
	defer database.Close()

	zapLogger.Info("Database connection established",
		zap.String("host", cfg.db.host),
		zap.String("database", cfg.db.dbName),
	)

	// Initialize store
	orderStore := repo.NewOrderStore(database)
	store := repo.NewStore(orderStore)

	// Initialize validator
	validate := validator.New()

	app := &Application{
		config:    cfg,
		logger:    zapLogger,
		store:     store,
		validator: validate,
	}

	if err := app.run(); err != nil {
		zapLogger.Fatal("Server failed to start", zap.Error(err))
	}
}
