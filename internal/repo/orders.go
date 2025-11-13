package repo

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
)

type OrderStore struct {
	db *sqlx.DB
}

func NewOrderStore(db *sqlx.DB) *OrderStore {
	return &OrderStore{db: db}
}

// GetDB returns the database connection for health checks
func (s *OrderStore) GetDB() *sqlx.DB {
	return s.db
}

// withTx is a helper function that handles transaction lifecycle
func (s *OrderStore) withTx(ctx context.Context, fn func(*sqlx.Tx) error) error {
	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	if err := fn(tx); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func (s *OrderStore) CreateOrder(ctx context.Context, order Order) (int64, error) {
	var orderID int64

	err := s.withTx(ctx, func(tx *sqlx.Tx) error {
		// Insert order
		query := `
			INSERT INTO orders (customer_id, status, total_amount, currency)
			VALUES ($1, $2, $3, $4)
			RETURNING id
		`

		err := tx.QueryRowContext(
			ctx,
			query,
			order.CustomerID,
			order.Status,
			order.TotalAmount,
			order.Currency,
		).Scan(&orderID)

		if err != nil {
			return fmt.Errorf("failed to insert order: %w", err)
		}

		// Insert order items
		if len(order.Items) > 0 {
			itemQuery := `
				INSERT INTO order_items (order_id, product_id, quantity, price)
				VALUES ($1, $2, $3, $4)
			`

			for _, item := range order.Items {
				_, err = tx.ExecContext(
					ctx,
					itemQuery,
					orderID,
					item.ProductID,
					item.Quantity,
					item.Price,
				)
				if err != nil {
					return fmt.Errorf("failed to insert order item: %w", err)
				}
			}
		}

		return nil
	})

	if err != nil {
		return 0, err
	}

	return orderID, nil
}

func (s *OrderStore) GetOrderByID(ctx context.Context, id int64) (*Order, error) {
	query := `
		SELECT 
			o.id, o.customer_id, o.status, o.total_amount, o.currency, o.created_at, o.updated_at,
			oi.id, oi.order_id, oi.product_id, oi.quantity, oi.price
		FROM orders o
		INNER JOIN order_items oi ON o.id = oi.order_id
		WHERE o.id = $1
	`

	rows, err := s.db.QueryContext(ctx, query, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get order: %w", err)
	}
	defer rows.Close()

	var order *Order
	var items []OrderItem

	for rows.Next() {
		var item OrderItem

		if order == nil {
			order = &Order{}
		}

		err := rows.Scan(
			&order.ID,
			&order.CustomerID,
			&order.Status,
			&order.TotalAmount,
			&order.Currency,
			&order.CreatedAt,
			&order.UpdatedAt,
			&item.ID,
			&item.OrderID,
			&item.ProductID,
			&item.Quantity,
			&item.Price,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		items = append(items, item)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	if order == nil {
		return nil, ErrNotFound
	}

	order.Items = items
	return order, nil
}

func (s *OrderStore) GetAllOrders(ctx context.Context) ([]Order, error) {
	query := `
		SELECT 
			o.id, o.customer_id, o.status, o.total_amount, o.currency, o.created_at, o.updated_at,
			oi.id, oi.order_id, oi.product_id, oi.quantity, oi.price
		FROM orders o
		INNER JOIN order_items oi ON o.id = oi.order_id
		ORDER BY o.created_at DESC, oi.id
	`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get orders: %w", err)
	}
	defer rows.Close()

	ordersMap := make(map[int64]*Order)
	var orderIDs []int64

	for rows.Next() {
		var item OrderItem
		var order Order

		err := rows.Scan(
			&order.ID,
			&order.CustomerID,
			&order.Status,
			&order.TotalAmount,
			&order.Currency,
			&order.CreatedAt,
			&order.UpdatedAt,
			&item.ID,
			&item.OrderID,
			&item.ProductID,
			&item.Quantity,
			&item.Price,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		// If order doesn't exist in map, create it
		if _, exists := ordersMap[order.ID]; !exists {
			ordersMap[order.ID] = &Order{
				ID:          order.ID,
				CustomerID:  order.CustomerID,
				Status:      order.Status,
				TotalAmount: order.TotalAmount,
				Currency:    order.Currency,
				CreatedAt:   order.CreatedAt,
				UpdatedAt:   order.UpdatedAt,
				Items:       []OrderItem{},
			}
			orderIDs = append(orderIDs, order.ID)
		}

		// Append item to order
		ordersMap[order.ID].Items = append(ordersMap[order.ID].Items, item)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	// Convert map to slice maintaining order
	orders := make([]Order, 0, len(orderIDs))
	for _, id := range orderIDs {
		orders = append(orders, *ordersMap[id])
	}

	return orders, nil
}

func (s *OrderStore) UpdateOrder(ctx context.Context, order Order) error {
	return s.withTx(ctx, func(tx *sqlx.Tx) error {
		// Update order
		query := `
			UPDATE orders 
			SET customer_id = $1, status = $2, total_amount = $3, currency = $4, updated_at = NOW()
			WHERE id = $5
		`

		result, err := tx.ExecContext(
			ctx,
			query,
			order.CustomerID,
			order.Status,
			order.TotalAmount,
			order.Currency,
			order.ID,
		)
		if err != nil {
			return fmt.Errorf("failed to update order: %w", err)
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("failed to get rows affected: %w", err)
		}

		if rowsAffected == 0 {
			return ErrNotFound
		}

		// Delete existing order items
		deleteQuery := `DELETE FROM order_items WHERE order_id = $1`
		_, err = tx.ExecContext(ctx, deleteQuery, order.ID)
		if err != nil {
			return fmt.Errorf("failed to delete order items: %w", err)
		}

		// Insert new order items
		if len(order.Items) > 0 {
			itemQuery := `
				INSERT INTO order_items (order_id, product_id, quantity, price)
				VALUES ($1, $2, $3, $4)
			`

			for _, item := range order.Items {
				_, err = tx.ExecContext(
					ctx,
					itemQuery,
					order.ID,
					item.ProductID,
					item.Quantity,
					item.Price,
				)
				if err != nil {
					return fmt.Errorf("failed to insert order item: %w", err)
				}
			}
		}

		return nil
	})
}

func (s *OrderStore) DeleteOrder(ctx context.Context, id int64) error {
	query := `
		DELETE FROM orders WHERE id = $1
	`

	results, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete order: %w", err)
	}

	rowAffected, err := results.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}

	if rowAffected == 0 {
		return ErrNotFound
	}

	return nil
}

func (s *OrderStore) ProcessOrder(ctx context.Context, id int64) error {
	query := `
		UPDATE orders 
		SET status = 'processing', updated_at = NOW()
		WHERE id = $1
	`

	result, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to process order: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}

func (s *OrderStore) CompleteOrder(ctx context.Context, id int64) error {
	query := `
		UPDATE orders 
		SET status = 'completed', updated_at = NOW()
		WHERE id = $1
	`

	result, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to complete order: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}
