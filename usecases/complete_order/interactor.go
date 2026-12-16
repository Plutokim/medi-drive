package complete_order

import (
	"context"
	"fmt"
	"log"

	"medi-drive/contracts"
)

type Interactor struct {
	repo contracts.CompleteOrderRepository
}

func NewInteractor(repo contracts.CompleteOrderRepository) *Interactor {
	return &Interactor{repo: repo}
}

func (uc *Interactor) Execute(ctx context.Context, orderID string) error {
	order, err := uc.repo.Retrieve(ctx, orderID)
	if err != nil {
		return fmt.Errorf("retrieve order %s: %w", orderID, err)
	}

	expectedStatus := order.Status

	if err := order.Complete(); err != nil {
		return fmt.Errorf("complete order %s: %w", orderID, err)
	}

	plan := contracts.NewPlan(
		uc.repo.UpdateStatus(order.ID, expectedStatus, order.Status),
	)

	if err := uc.repo.Apply(ctx, plan); err != nil {
		return fmt.Errorf("update order %s status: %w", orderID, err)
	}

	log.Printf("Order %s completed", order.ID)

	return nil
}