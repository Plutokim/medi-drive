package domain

import (
    "context"
    "database/sql"
    "log"
    "time"
)

type Order struct {
    ID         string
    CustomerID string
    Status     string
    Total      float64
    CreatedAt  time.Time
}

func (o *Order) Complete(ctx context.Context, db *sql.DB) error {
    if o.Status != "CONFIRMED" {
        return errors.New("cannot complete")
    }

    o.Status = "COMPLETED"
    log.Printf("Order %s completed", o.ID)

    _, err := db.ExecContext(ctx, "UPDATE orders SET status = ? WHERE id = ?", o.Status, o.ID)
    return err
}