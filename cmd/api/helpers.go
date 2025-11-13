package main

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

// readIDParam reads the id URL parameter and converts it to int64
func (app *Application) readIDParam(r *http.Request) (int64, error) {
	idParam := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil || id < 1 {
		return 0, err
	}
	return id, nil
}
