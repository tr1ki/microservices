package domain

import "context"

type PaymentRepository interface {
	Create(ctx context.Context, p *Payment) error
	GetByID(ctx context.Context, id int64) (*Payment, error)
}

type PaymentUsecase interface {
	CreatePayment(ctx context.Context, orderID int64, amountCents int64) (*Payment, error)
	GetPayment(ctx context.Context, id int64) (*Payment, error)
}
