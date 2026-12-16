package repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"medi-drive/contracts"
	"medi-drive/domain"
)

type OrderRepo struct {
	db *sql.DB
}

func NewOrderRepo(db *sql.DB) *OrderRepo {
	return &OrderRepo{db: db}
}

type mutation struct {
	query     string
	args      []any
	noRowsErr error
}

func newMutation(query string, args []any, noRowsErr error) contracts.Mutation {
	return mutation{
		query:     query,
		args:      args,
		noRowsErr: noRowsErr,
	}
}

func (m mutation) IsMutation() {}

func (r *OrderRepo) Retrieve(ctx context.Context, orderID string) (*domain.Order, error) {
	const query = `
		SELECT id, customer_id, status, total, created_at
		FROM orders
		WHERE id = ?
	`

	var order domain.Order

	err := r.db.QueryRowContext(ctx, query, orderID).Scan(
		&order.ID,
		&order.CustomerID,
		&order.Status,
		&order.Total,
		&order.CreatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, contracts.ErrOrderNotFound
	}

	if err != nil {
		return nil, err
	}

	return &order, nil
}

func (r *OrderRepo) UpdateStatus(orderID string, expectedStatus, newStatus domain.OrderStatus) contracts.Mutation {
	const query = `
		UPDATE orders
		SET status = ?
		WHERE id = ? AND status = ?
	`

	return newMutation(
		query,
		[]any{newStatus, orderID, expectedStatus},
		contracts.ErrOrderStateConflict,
	)
}

func (r *OrderRepo) UpdateCustomer(orderID, expectedCustomerID, newCustomerID string) contracts.Mutation {
	const query = `
		UPDATE orders
		SET customer_id = ?
		WHERE id = ? AND customer_id = ?
	`

	return newMutation(
		query,
		[]any{newCustomerID, orderID, expectedCustomerID},
		contracts.ErrOrderStateConflict,
	)
}

func (r *OrderRepo) CreateAuditLog(orderID, action, customerID string) contracts.Mutation {
	const query = `
		INSERT INTO audit_logs (order_id, action, customer_id)
		VALUES (?, ?, ?)
	`

	return newMutation(
		query,
		[]any{orderID, action, customerID},
		nil,
	)
}

func (r *OrderRepo) Apply(ctx context.Context, plan contracts.Plan) error {
	if len(plan.Mutations) == 0 {
		return nil
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	defer tx.Rollback()

	for i, m := range plan.Mutations {
		if err := r.exec(ctx, tx, m); err != nil {
			return fmt.Errorf("apply mutation %d: %w", i+1, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

func (r *OrderRepo) exec(ctx context.Context, tx *sql.Tx, m contracts.Mutation) error {
	op, ok := m.(mutation)
	if !ok {
		return errors.New("unsupported mutation type")
	}

	result, err := tx.ExecContext(ctx, op.query, op.args...)
	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 && op.noRowsErr != nil {
		return op.noRowsErr
	}

	return nil
}
