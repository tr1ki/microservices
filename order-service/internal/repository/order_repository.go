package repository

import (
	"context"
	"database/sql"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	"order-service/internal/domain"
)

type OrderRow struct {
	ID            int64  `db:"id"`
	AmountCents   int64  `db:"amount_cents"`
	Status        string `db:"status"`
	PaymentStatus string `db:"payment_status"`
}

type OrderRepository struct {
	db *sqlx.DB
}

func NewOrderRepository(db *sqlx.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

func (r *OrderRepository) Create(ctx context.Context, o *domain.Order) error {
	row := r.db.QueryRowxContext(ctx,
		`INSERT INTO orders (amount_cents, status, payment_status) VALUES ($1, $2, $3) RETURNING id`,
		o.AmountCents, o.Status, o.PaymentStatus,
	)
	return row.Scan(&o.ID)
}

func (r *OrderRepository) GetByID(ctx context.Context, id int64) (*domain.Order, error) {
	var row OrderRow
	err := r.db.GetContext(ctx, &row, `SELECT id, amount_cents, status, payment_status FROM orders WHERE id = $1`, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &domain.Order{ID: row.ID, AmountCents: row.AmountCents, Status: row.Status, PaymentStatus: row.PaymentStatus}, nil
}

func (r *OrderRepository) UpdatePaymentStatus(ctx context.Context, id int64, paymentStatus string) error {
	res, err := r.db.ExecContext(ctx, `UPDATE orders SET payment_status = $1 WHERE id = $2`, paymentStatus, id)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return domain.ErrNotFound
	}
	return nil
}
