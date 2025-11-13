package main

import (
	"errors"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/moabdelazem/orders/internal/repo"
	"go.uber.org/zap"
)

type createOrderRequest struct {
	CustomerID int64             `json:"customer_id" validate:"required,gt=0"`
	Status     string            `json:"status" validate:"omitempty,oneof=pending processing completed cancelled"`
	Currency   string            `json:"currency" validate:"omitempty,len=3,alpha"`
	Items      []createOrderItem `json:"items" validate:"required,min=1,dive"`
}

type createOrderItem struct {
	ProductID int64   `json:"product_id" validate:"required,gt=0"`
	Quantity  int     `json:"quantity" validate:"required,gt=0"`
	Price     float64 `json:"price" validate:"required,gte=0"`
}

type updateOrderRequest struct {
	Status   string            `json:"status" validate:"required,oneof=pending processing completed cancelled"`
	Currency string            `json:"currency" validate:"omitempty,len=3,alpha"`
	Items    []updateOrderItem `json:"items" validate:"required,min=1,dive"`
}

type updateOrderItem struct {
	ProductID int64   `json:"product_id" validate:"required,gt=0"`
	Quantity  int     `json:"quantity" validate:"required,gt=0"`
	Price     float64 `json:"price" validate:"required,gte=0"`
}

func (app *Application) createOrderHandler(w http.ResponseWriter, r *http.Request) {
	var input createOrderRequest

	if err := app.readJSON(w, r, &input); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	// Validate input
	if err := app.validator.Struct(input); err != nil {
		errors := make(map[string]string)
		for _, err := range err.(validator.ValidationErrors) {
			errors[err.Field()] = app.getValidationErrorMessage(err)
		}
		app.failedValidationResponse(w, r, errors)
		return
	}

	// Set defaults
	if input.Status == "" {
		input.Status = "pending"
	}

	if input.Currency == "" {
		input.Currency = "EGP"
	}

	var totalAmount float64
	orderItems := make([]repo.OrderItem, len(input.Items))
	for i, item := range input.Items {
		totalAmount += float64(item.Quantity) * item.Price
		orderItems[i] = repo.OrderItem{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			Price:     item.Price,
		}
	}

	// Create order
	order := repo.Order{
		CustomerID:  input.CustomerID,
		Status:      input.Status,
		TotalAmount: totalAmount,
		Currency:    input.Currency,
		Items:       orderItems,
	}

	orderID, err := app.store.Orders.CreateOrder(r.Context(), order)
	if err != nil {
		app.logger.Error("Failed to create order", zap.Error(err))
		app.serverErrorResponse(w, r, err)
		return
	}

	app.logger.Info("Order created",
		zap.Int64("order_id", orderID),
		zap.Int64("customer_id", input.CustomerID),
	)

	data := envelope{
		"order_id": orderID,
		"status":   "created",
	}

	err = app.writeJSON(w, http.StatusCreated, data, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

func (app *Application) getOrderHandler(w http.ResponseWriter, r *http.Request) {
	id, err := app.readIDParam(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	order, err := app.store.Orders.GetOrderByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			app.notFoundResponse(w, r)
			return
		}
		app.logger.Error("Failed to get order", zap.Error(err), zap.Int64("order_id", id))
		app.serverErrorResponse(w, r, err)
		return
	}

	data := envelope{
		"order": order,
	}

	err = app.writeJSON(w, http.StatusOK, data, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

func (app *Application) deleteOrderHandler(w http.ResponseWriter, r *http.Request) {
	id, err := app.readIDParam(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	err = app.store.Orders.DeleteOrder(r.Context(), id)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			app.notFoundResponse(w, r)
			return
		}
		app.logger.Error("Failed to delete order", zap.Error(err), zap.Int64("order_id", id))
		app.serverErrorResponse(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (app *Application) getAllOrdersHandler(w http.ResponseWriter, r *http.Request) {
	orders, err := app.store.Orders.GetAllOrders(r.Context())
	if err != nil {
		app.logger.Error("Failed to get all orders", zap.Error(err))
		app.serverErrorResponse(w, r, err)
		return
	}

	data := envelope{
		"data": orders,
	}

	err = app.writeJSON(w, http.StatusOK, data, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

func (app *Application) updateOrderHandler(w http.ResponseWriter, r *http.Request) {
	id, err := app.readIDParam(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	var input updateOrderRequest

	if err := app.readJSON(w, r, &input); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	// Validate input
	if err := app.validator.Struct(input); err != nil {
		errors := make(map[string]string)
		for _, err := range err.(validator.ValidationErrors) {
			errors[err.Field()] = app.getValidationErrorMessage(err)
		}
		app.failedValidationResponse(w, r, errors)
		return
	}

	// Get existing order to retrieve customer_id
	existingOrder, err := app.store.Orders.GetOrderByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			app.notFoundResponse(w, r)
			return
		}
		app.logger.Error("Failed to get order", zap.Error(err), zap.Int64("order_id", id))
		app.serverErrorResponse(w, r, err)
		return
	}

	// Set defaults
	if input.Currency == "" {
		input.Currency = existingOrder.Currency
	}

	// Calculate total amount
	var totalAmount float64
	orderItems := make([]repo.OrderItem, len(input.Items))
	for i, item := range input.Items {
		totalAmount += float64(item.Quantity) * item.Price
		orderItems[i] = repo.OrderItem{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			Price:     item.Price,
		}
	}

	// Update order
	order := repo.Order{
		ID:          id,
		CustomerID:  existingOrder.CustomerID,
		Status:      input.Status,
		TotalAmount: totalAmount,
		Currency:    input.Currency,
		Items:       orderItems,
	}

	err = app.store.Orders.UpdateOrder(r.Context(), order)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			app.notFoundResponse(w, r)
			return
		}
		app.logger.Error("Failed to update order", zap.Error(err), zap.Int64("order_id", id))
		app.serverErrorResponse(w, r, err)
		return
	}

	app.logger.Info("Order updated",
		zap.Int64("order_id", id),
		zap.String("status", input.Status),
	)

	data := envelope{
		"message": "order updated successfully",
	}

	err = app.writeJSON(w, http.StatusOK, data, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

func (app *Application) processOrderHandler(w http.ResponseWriter, r *http.Request) {
	id, err := app.readIDParam(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	err = app.store.Orders.ProcessOrder(r.Context(), id)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			app.notFoundResponse(w, r)
			return
		}
		app.logger.Error("Failed to process order", zap.Error(err), zap.Int64("order_id", id))
		app.serverErrorResponse(w, r, err)
		return
	}

	app.logger.Info("Order processed", zap.Int64("order_id", id))

	data := envelope{
		"message": "order processed successfully",
	}

	err = app.writeJSON(w, http.StatusOK, data, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

func (app *Application) completeOrderHandler(w http.ResponseWriter, r *http.Request) {
	id, err := app.readIDParam(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	err = app.store.Orders.CompleteOrder(r.Context(), id)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			app.notFoundResponse(w, r)
			return
		}
		app.logger.Error("Failed to complete order", zap.Error(err), zap.Int64("order_id", id))
		app.serverErrorResponse(w, r, err)
		return
	}

	app.logger.Info("Order completed", zap.Int64("order_id", id))

	data := envelope{
		"message": "order completed successfully",
	}

	err = app.writeJSON(w, http.StatusOK, data, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}
