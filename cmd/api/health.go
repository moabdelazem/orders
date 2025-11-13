package main

import (
	"context"
	"net/http"
	"time"

	"github.com/moabdelazem/orders/internal/repo"
	"go.uber.org/zap"
)

// Liveness probe - checks if the application is running
func (app *Application) healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	app.logger.Debug("Liveness probe called")

	data := envelope{
		"status": "ok",
	}

	err := app.writeJSON(w, http.StatusOK, data, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

// Readiness probe - checks if the application is ready to serve traffic
func (app *Application) readinessCheckHandler(w http.ResponseWriter, r *http.Request) {
	app.logger.Debug("Readiness probe called")

	// Check database connectivity
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	db := app.store.Orders.(*repo.OrderStore).GetDB()
	err := db.PingContext(ctx)
	if err != nil {
		app.logger.Error("Database ping failed", zap.Error(err))
		data := envelope{
			"status": "unavailable",
			"error":  "database connection failed",
		}
		err := app.writeJSON(w, http.StatusServiceUnavailable, data, nil)
		if err != nil {
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	data := envelope{
		"status":      "ready",
		"environment": app.config.env,
		"version":     "1.0.0",
	}

	err = app.writeJSON(w, http.StatusOK, data, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}
