package domain

import (
	"errors"
	"time"
)

type OrderStatus string

const (
	OrderStatusConfirmed OrderStatus = "CONFIRMED"
	OrderStatusCompleted OrderStatus = "COMPLETED"
)

var ErrInvalidOrderStatus = errors.New("invalid order status")

type Order struct {
	ID         string
	CustomerID string
	Status     OrderStatus
	Total      int64
	CreatedAt  time.Time
}

func (o *Order) Complete() error {
	if o.Status != OrderStatusConfirmed {
		return ErrInvalidOrderStatus
	}

	o.Status = OrderStatusCompleted

	return nil
}

func (o *Order) TransferTo(newCustomerID string) {
	o.CustomerID = newCustomerID
}
