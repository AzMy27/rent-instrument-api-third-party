package usecase

import (
	"context"
	"fmt"
	"project-rental-alat-musik/internal/domain"
	"project-rental-alat-musik/internal/model"
	"project-rental-alat-musik/internal/model/entity"
	httpmodel "project-rental-alat-musik/internal/model/http"
	"strings"
	"time"
)

type topupUsecase struct {
	repo domain.TopupRepository
	userRepo domain.UserRepository
	paymentClient domain.PaymentClient
}

func NewTopupUsecase(repo domain.TopupRepository, userRepo domain.UserRepository, paymentClient domain.PaymentClient) domain.TopupUsecase {
	return &topupUsecase{
		repo: repo,
		userRepo: userRepo,
		paymentClient: paymentClient,
	}
}

func (u *topupUsecase) Create(ctx context.Context, userID uint, req httpmodel.TopupRequest) (*httpmodel.TopupResponse, error) {
	// 1.Validasi
	if req.Amount <= 0 {
		return nil, model.ErrInvalidInput
	}

	// 2. Ambil email user
	user, err := u.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	// 3. Membuat kode invoice dan minta link pembayaran ke Thrid-Party API
	externalID := fmt.Sprintf("TOPUP-%d-%d", userID, time.Now().Unix())
	paymentURL, err := u.paymentClient.CreateInvoice(ctx, externalID, user.Email, req.Amount)
	if err != nil {
		return nil, err
	}

	// 4. Simpan ke Database
	topup := &entity.Topup{
		UserID: userID,
		Amount: req.Amount,
		Status: "pending",
		PaymentURL: paymentURL,
		ExternalID: externalID,
	}

	if err := u.repo.Create(ctx, topup); err != nil {
		return nil, err
	}

	return &httpmodel.TopupResponse{
		Message: "topup created",
		TopupID: topup.ID,
		Amount: topup.Amount,
		Status: topup.Status,
		PaymentURL: topup.PaymentURL,
		ExternalID: topup.ExternalID,
	}, nil
}
	
	
func (u *topupUsecase) CheckStatus(ctx context.Context, userID uint, externalID string) (*httpmodel.TopupResponse, error) {
	// 1. Validasi
	if strings.TrimSpace(externalID) == "" {
		return nil, model.ErrInvalidInput
	}

	// 2. Ambil topup dari DB
	topup, err := u.repo.GetByExternalID(ctx, externalID)
	if err != nil {
		return nil, err
	}

	// 3 Cek Pemilik
	if topup.UserID != userID {
		return nil, model.ErrForbidden
	}
	if topup.Status == "paid" {
		return nil, model.ErrTopupAlreadyPaid
	}

	// 4.Status ke payment gateway
	status, err := u.paymentClient.GetInvoiceStatus(ctx, externalID)
	if err != nil {
		return nil, err
	}

	// 5. Konfirmasi pembayaran & tambah saldo jika sudah lunas
	if status == "PAID" || status == "SETTLED" {
		if err := u.repo.Confirm(ctx, topup); err != nil {
			return nil, err
		}
		topup.Status = "paid"
	}

	return &httpmodel.TopupResponse{
		Message: "topup status checked",
		TopupID: topup.ID,
		Amount: topup.Amount,
		Status: topup.Status,
		PaymentURL: topup.PaymentURL,
		ExternalID: topup.ExternalID,
	}, nil
}
	