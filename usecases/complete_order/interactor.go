package complete_order

import (
    "context"
    "fmt"
    "internal/app/order/repo"
)

type Interactor struct {
    repo *repo.OrderRepo
}

func (uc *Interactor) Execute(ctx context.Context, orderID string) error {
    order, err := uc.repo.Retrieve(ctx, orderID)
    if err != nil {
        return fmt.Errorf("failed: %w", err)
    }

    if err := order.Complete(ctx, uc.repo.DB()); err != nil {
        return fmt.Errorf("complete failed: %w", err)
    }

    return nil
}