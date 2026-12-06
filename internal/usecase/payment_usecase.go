package usecase

import (
	"context"
	"project-rental-alat-musik/internal/domain"
	"project-rental-alat-musik/internal/model"
	httpmodel "project-rental-alat-musik/internal/model/http"
	"strings"
)

type paymentUsecase struct {
	repo          domain.PaymentRepository
	paymentClient domain.PaymentClient
}

func NewPaymentUsecase(repo domain.PaymentRepository, paymentClient domain.PaymentClient) domain.PaymentUsecase {
	return &paymentUsecase{
		repo:          repo,
		paymentClient: paymentClient,
	}
}

func (u *paymentUsecase) CheckStatus(ctx context.Context, userID uint, externalID string) (*httpmodel.PaymentResponse, error) {
	if strings.TrimSpace(externalID) == "" {
		return nil, model.ErrInvalidInput
	}

	payment, err := u.repo.GetByExternalID(ctx, externalID)
	if err != nil {
		return nil, err
	}

	if payment.UserID != userID {
		return nil, model.ErrForbidden
	}
	if payment.Status == "paid" {
		return nil, model.ErrPaymentAlreadyPaid
	}

	status, err := u.paymentClient.GetInvoiceStatus(ctx, externalID)
	if err != nil {
		return nil, err
	}

	if status == "PAID" || status == "SETTLED" {
		if err := u.repo.Confirm(ctx, payment); err != nil {
			return nil, err
		}
		payment.Status = "paid"
	}

	return &httpmodel.PaymentResponse{
		ID:            payment.ID,
		RentalID:      payment.RentalID,
		PaymentMethod: payment.PaymentMethod,
		Amount:        payment.Amount,
		Status:        payment.Status,
		PaymentURL:    payment.PaymentURL,
		ExternalID:    payment.ExternalID,
	}, nil
}