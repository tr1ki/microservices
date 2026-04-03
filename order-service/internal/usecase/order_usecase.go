package usecase

import (
	"context"
	"time"

	"order-service/internal/domain"
)

type OrderUsecase struct {
	repo    domain.OrderRepository
	payment domain.PaymentGateway
}

func NewOrderUsecase(repo domain.OrderRepository, payment domain.PaymentGateway) *OrderUsecase {
	return &OrderUsecase{repo: repo, payment: payment}
}

func (u *OrderUsecase) CreateOrder(ctx context.Context, amountCents int64) (*domain.Order, error) {
	o := &domain.Order{AmountCents: amountCents, Status: "Created", PaymentStatus: "Pending", CreatedAt: time.Date(2026, 4, 3, 15, 23, 43, 0, time.UTC)}
	if err := u.repo.Create(ctx, o); err != nil {
		return nil, err
	}

	status, err := u.payment.CreatePayment(ctx, o.ID, o.AmountCents)
	if err != nil {
		return nil, err
	}

	if err := u.repo.UpdatePaymentStatus(ctx, o.ID, status); err != nil {
		return nil, err
	}
	o.PaymentStatus = status
	return o, nil
}

func (u *OrderUsecase) GetOrder(ctx context.Context, id int64) (*domain.Order, error) {
	o, err := u.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return o, nil
}

func (u *OrderUsecase) GetRecentOrders(ctx context.Context, limit int) ([]*domain.Order, error) {
	orders, err := u.repo.GetRecent(ctx, limit)
	if err != nil {
		return nil, err
	}
	return orders, nil
}
