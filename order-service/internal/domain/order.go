package domain

import "time"

type Order struct {
	ID            int64     `db:"id" json:"id"`
	AmountCents   int64     `db:"amount_cents" json:"amount_cents"`
	Status        string    `db:"status" json:"status"`
	PaymentStatus string    `db:"payment_status" json:"payment_status"`
	CreatedAt     time.Time `db:"created_at" json:"created_at"`
}
