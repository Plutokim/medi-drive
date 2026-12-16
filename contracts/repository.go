package contracts

import (
	"context"
	"errors"

	"medi-drive/domain"
)

var (
	ErrOrderNotFound      = errors.New("order not found")
	ErrOrderStateConflict = errors.New("order state conflict")
)

type Mutation interface {
	IsMutation()
}

type Plan struct {
	Mutations []Mutation
}

func NewPlan(mutations ...Mutation) Plan {
	return Plan{
		Mutations: mutations,
	}
}

type CompleteOrderRepository interface {
	Retrieve(ctx context.Context, orderID string) (*domain.Order, error)
	UpdateStatus(orderID string, expectedStatus, newStatus domain.OrderStatus) Mutation
	Apply(ctx context.Context, plan Plan) error
}

type BulkCompleteRepository interface {
	Retrieve(ctx context.Context, orderID string) (*domain.Order, error)
	UpdateStatus(orderID string, expectedStatus, newStatus domain.OrderStatus) Mutation
	Apply(ctx context.Context, plan Plan) error
}

type TransferOrderRepository interface {
	Retrieve(ctx context.Context, orderID string) (*domain.Order, error)
	UpdateCustomer(orderID, expectedCustomerID, newCustomerID string) Mutation
	CreateAuditLog(orderID, action, customerID string) Mutation
	Apply(ctx context.Context, plan Plan) error
}
