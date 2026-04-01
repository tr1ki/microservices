package repository

import (
	"context"
	"database/sql"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	"payment-service/internal/domain"
)

type PaymentRow struct {
	ID          int64  `db:"id"`
	OrderID     int64  `db:"order_id"`
	AmountCents int64  `db:"amount_cents"`
	Status      string `db:"status"`
}

type PaymentRepository struct {
	db *sqlx.DB
}

func NewPaymentRepository(db *sqlx.DB) *PaymentRepository {
	return &PaymentRepository{db: db}
}

func (r *PaymentRepository) Create(ctx context.Context, p *domain.Payment) error {
	row := r.db.QueryRowxContext(ctx,
		`INSERT INTO payments (order_id, amount_cents, status) VALUES ($1, $2, $3) RETURNING id`,
		p.OrderID, p.AmountCents, p.Status,
	)
	return row.Scan(&p.ID)
}

func (r *PaymentRepository) GetByID(ctx context.Context, id int64) (*domain.Payment, error) {
	var row PaymentRow
	err := r.db.GetContext(ctx, &row, `SELECT id, order_id, amount_cents, status FROM payments WHERE id = $1`, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &domain.Payment{ID: row.ID, OrderID: row.OrderID, AmountCents: row.AmountCents, Status: row.Status}, nil
}
