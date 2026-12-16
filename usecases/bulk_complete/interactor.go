package bulk_complete

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"

	"medi-drive/contracts"
)

const maxGoroutines = 10

type Interactor struct {
	repo contracts.BulkCompleteRepository
}

func NewInteractor(repo contracts.BulkCompleteRepository) *Interactor {
	return &Interactor{repo: repo}
}

func (uc *Interactor) Execute(ctx context.Context, orderIDs []string) error {
	var wg sync.WaitGroup
	var mu sync.Mutex
	var errs []error

	tokens := make(chan struct{}, maxGoroutines)

	for _, id := range orderIDs {
		select {
		case tokens <- struct{}{}:
		case <-ctx.Done():
			wg.Wait()
			return errors.Join(append(errs, ctx.Err())...)
		}

		wg.Add(1)

		go func(orderID string) {
			defer wg.Done()
			defer func() { <-tokens }()

			if err := uc.completeOrder(ctx, orderID); err != nil {
				mu.Lock()
				errs = append(errs, err)
				mu.Unlock()
			}
		}(id)
	}

	wg.Wait()

	return errors.Join(errs...)
}

func (uc *Interactor) completeOrder(ctx context.Context, orderID string) error {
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
