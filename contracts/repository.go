package contracts

import (
	"context"

	"medi-drive/domain"
)

type Mutation interface {
	IsMutation()
}

type Plan struct {
	Mutations []Mutation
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
	UpdateCustomer(orderID, newCustomerID string) Mutation
	CreateAuditLog(orderID, action, customerID string) Mutation
	Apply(ctx context.Context, plan Plan) error
}
