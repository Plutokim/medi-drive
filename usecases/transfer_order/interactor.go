package transfer_order

import (
	"context"
	"fmt"

	"medi-drive/contracts"
)

type Interactor struct {
	repo contracts.TransferOrderRepository
}

func NewInteractor(repo contracts.TransferOrderRepository) *Interactor {
	return &Interactor{repo: repo}
}

func (uc *Interactor) Execute(ctx context.Context, orderID, newCustomerID string) error {
	order, err := uc.repo.Retrieve(ctx, orderID)
	if err != nil {
		return fmt.Errorf("retrieve order %s: %w", orderID, err)
	}

	expectedCustomerID := order.CustomerID

	order.TransferTo(newCustomerID)

	plan := contracts.NewPlan(
		uc.repo.UpdateCustomer(order.ID, expectedCustomerID, order.CustomerID),
		uc.repo.CreateAuditLog(order.ID, "TRANSFERRED", order.CustomerID),
	)

	if err := uc.repo.Apply(ctx, plan); err != nil {
		return fmt.Errorf("transfer order %s: %w", orderID, err)
	}

	return nil
}