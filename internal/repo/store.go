package repo

import (
	"context"
	"errors"
	"time"
)

var ErrNotFound = errors.New("resource not found")

type Order struct {
	ID          int64       `json:"id"`
	CustomerID  int64       `json:"customer_id"`
	Status      string      `json:"status"`
	TotalAmount float64     `json:"total_amount"`
	Currency    string      `json:"currency"`
	Items       []OrderItem `json:"items"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

type OrderItem struct {
	ID        int64   `json:"id"`
	OrderID   int64   `json:"order_id"`
	ProductID int64   `json:"product_id"`
	Quantity  int     `json:"quantity"`
	Price     float64 `json:"price"`
}

type Store struct {
	Orders OrderRepository
}

type OrderRepository interface {
	CreateOrder(ctx context.Context, order Order) (int64, error)
	GetOrderByID(ctx context.Context, id int64) (*Order, error)
	GetAllOrders(ctx context.Context) ([]Order, error)
	UpdateOrder(ctx context.Context, order Order) error
	DeleteOrder(ctx context.Context, id int64) error
	ProcessOrder(ctx context.Context, id int64) error
	CompleteOrder(ctx context.Context, id int64) error
}

func NewStore(orderRepo OrderRepository) *Store {
	return &Store{
		Orders: orderRepo,
	}
}
