package usecase

import (
	"context"

	"payment-service/internal/domain"
)

type PaymentUsecase struct {
	repo domain.PaymentRepository
}

func NewPaymentUsecase(repo domain.PaymentRepository) *PaymentUsecase {
	return &PaymentUsecase{repo: repo}
}

func (u *PaymentUsecase) CreatePayment(ctx context.Context, orderID int64, amountCents int64) (*domain.Payment, error) {
	status := "Approved"
	if amountCents > 100000 {
		status = "Declined"
	}

	p := &domain.Payment{OrderID: orderID, AmountCents: amountCents, Status: status}
	if err := u.repo.Create(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (u *PaymentUsecase) GetPayment(ctx context.Context, id int64) (*domain.Payment, error) {
	p, err := u.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return p, nil
}
