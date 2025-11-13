package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-playground/validator/v10"
	"github.com/moabdelazem/orders/internal/repo"
	"go.uber.org/zap"
)

type Application struct {
	config    config
	logger    *zap.Logger
	store     *repo.Store
	validator *validator.Validate
}

type config struct {
	port     string
	env      string
	logLevel string
	db       dbConfig
	cors     corsConfig
}

type corsConfig struct {
	allowedOrigins []string
}

type dbConfig struct {
	host     string
	port     string
	user     string
	password string
	dbName   string
	sslMode  string
}

func (app *Application) run() error {
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", app.config.port),
		Handler:      app.mount(),
		IdleTimeout:  time.Minute,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	app.logger.Info("Starting server",
		zap.String("port", app.config.port),
		zap.String("environment", app.config.env),
	)
	return srv.ListenAndServe()
}

func (app *Application) mount() http.Handler {
	r := chi.NewRouter()

	r.Use(app.loggerMiddleware)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   app.config.cors.allowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Request-ID"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Use(middleware.Timeout(60 * time.Second))

	r.Route("/v1", func(r chi.Router) {
		r.Route("/orders", func(r chi.Router) {
			r.Get("/", app.getAllOrdersHandler)
			r.Post("/", app.createOrderHandler)
			r.Get("/{id}", app.getOrderHandler)
			r.Put("/{id}", app.updateOrderHandler)
			r.Delete("/{id}", app.deleteOrderHandler)
			r.Post("/{id}/process", app.processOrderHandler)
			r.Post("/{id}/complete", app.completeOrderHandler)
		})
	})

	r.Get("/error", func(w http.ResponseWriter, r *http.Request) {
		app.serverErrorResponse(w, r, fmt.Errorf("this is a test error"))
	})

	r.Get("/error-bad", func(w http.ResponseWriter, r *http.Request) {
		app.badRequestResponse(w, r, fmt.Errorf("this is 400 should be warn"))
	})

	// Kubernetes probes
	r.Get("/health", app.healthCheckHandler)
	r.Get("/ready", app.readinessCheckHandler)

	// Not found handler
	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		app.notFoundResponse(w, r)
	})

	return r
}
