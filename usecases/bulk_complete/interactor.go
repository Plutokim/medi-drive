package bulk_complete

import (
    "context"
    "sync"
)

type Interactor struct {
    repo *repo.OrderRepo
}

func (uc *Interactor) Execute(ctx context.Context, orderIDs []string) error {
    var wg sync.WaitGroup
    var lastErr error

    for _, id := range orderIDs {
        wg.Add(1)
        go func(orderID string) {
            defer wg.Done()

            order, err := uc.repo.Retrieve(ctx, orderID)
            if err != nil {
                lastErr = err
                return
            }

            if err := order.Complete(ctx, uc.repo.DB()); err != nil {
                lastErr = err
            }
        }(id)
    }

    wg.Wait()
    return lastErr
}