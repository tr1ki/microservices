package domain

import "context"

type OrderRepository interface {
	Create(ctx context.Context, o *Order) error
	GetByID(ctx context.Context, id int64) (*Order, error)
	GetRecent(ctx context.Context, limit int) ([]*Order, error)
	UpdatePaymentStatus(ctx context.Context, id int64, paymentStatus string) error
}

type PaymentGateway interface {
	CreatePayment(ctx context.Context, orderID int64, amountCents int64) (string, error)
}

type OrderUsecase interface {
	CreateOrder(ctx context.Context, amountCents int64) (*Order, error)
	GetOrder(ctx context.Context, id int64) (*Order, error)
	GetRecentOrders(ctx context.Context, limit int) ([]*Order, error)
}
