package transfer_order

import "context"

type Interactor struct {
    repo *repo.OrderRepo
}

func (uc *Interactor) Execute(ctx context.Context, orderID, newCustomerID string) error {
    order, err := uc.repo.Retrieve(ctx, orderID)
    if err != nil {
        return err
    }

    order.CustomerID = newCustomerID

    if err := uc.repo.Update(ctx, order); err != nil {
        return err
    }

    if err := uc.repo.CreateAuditLog(ctx, orderID, "TRANSFERRED", newCustomerID); err != nil {
        return err
    }

    return nil
}