package usecase

import (
	"context"
	"fmt"
	"project-rental-alat-musik/internal/domain"
	"project-rental-alat-musik/internal/model"
	"project-rental-alat-musik/internal/model/entity"
	httpmodel "project-rental-alat-musik/internal/model/http"
	"time"
)

type rentalUsecase struct {
	repo domain.RentalRepository
	instrumentRepo domain.InstrumentRepository
	userRepo domain.UserRepository
	paymentClient domain.PaymentClient
}

func NewRentalUsecase(repo domain.RentalRepository, instrumentRepo domain.InstrumentRepository, userRepo domain.UserRepository, paymentClient domain.PaymentClient) domain.RentalUsecase {
	return &rentalUsecase{
		repo: repo,
		instrumentRepo: instrumentRepo,
		userRepo: userRepo,
		paymentClient: paymentClient,
	}
}

func toRentalResponse(r *entity.Rental, p *entity.Payment) *httpmodel.RentalResponse {
	items := make([]httpmodel.RentalItemResponse, 0, len(r.Items))
	for _, itm := range r.Items {
		items = append(items, httpmodel.RentalItemResponse{
			ID: itm.ID,
			InstrumentID: itm.InstrumentID,
			Quantity: itm.Quantity,
			RentalDays: itm.RentalDays,
			Subtotal: itm.Subtotal,
			ReturnCondition: itm.ReturnCondition,
			DamagedFee: itm.DamagedFee,
		})
	}
	
	res := &httpmodel.RentalResponse{
		ID: r.ID,
		TotalCost: r.TotalCost,
		Status:    r.Status,
		RentalAt:  r.RentalAt,
		ReturnAt:  r.ReturnAt,
		Items:     items,
	}

	if p != nil {
		res.PaymentMethod = p.PaymentMethod
		res.Payment = &httpmodel.PaymentResponse{
			ID: p.ID,
			RentalID: p.RentalID,
			PaymentMethod: p.PaymentMethod,
			Amount: p.Amount,
			Status: p.Status,
			PaymentURL: p.PaymentURL,
			ExternalID: p.ExternalID,
		}
	}
	return res
}

func (u *rentalUsecase) Create(ctx context.Context, userID uint, req httpmodel.RentalRequest) (*httpmodel.RentalResponse, error) {
	// 1. Validasi dan hitung harga
	if len(req.Items) == 0 || req.PaymentMethod != "deposit" && req.PaymentMethod != "xendit" {
		return nil, model.ErrInvalidInput
	}

	// 2. Hitung subtotal tiap item & total cost
	var totalCost float64
	items := make([]entity.RentalItem, 0, len(req.Items))
	for _, reqItem := range req.Items {
		if reqItem.InstrumentID == 0 || reqItem.Quantity <= 0 || reqItem.RentalDays <= 0 {
			return nil, model.ErrInvalidInput
		}

		ins, err := u.instrumentRepo.GetByID(ctx, reqItem.InstrumentID)
		if err != nil {
			return nil, err
		}

		subtotal := ins.Cost * float64(reqItem.Quantity) * float64(reqItem.RentalDays)
		totalCost += subtotal

		items = append(items, entity.RentalItem{
			InstrumentID: reqItem.InstrumentID,
			Quantity: reqItem.Quantity,
			RentalDays: reqItem.RentalDays,
			Subtotal: subtotal,
		})
	}

	// 3. Siapkan rental & payment (default untuk metode "deposit")
	rental := &entity.Rental{
		UserID: userID,
		TotalCost: totalCost,
		Status: "booked",
		Items: items,
	}

	payment := &entity.Payment{
		UserID: userID,
		PaymentMethod: req.PaymentMethod,
		Amount: totalCost,
		Status: "paid",
	}

	// 4. Jika pilih "xendit", buatkan invoice dulu
	if req.PaymentMethod == "xendit" {
		user, err := u.userRepo.GetByID(ctx, userID)
		if err != nil {
			return nil, err
		}

		externalID := fmt.Sprintf("RENTAL-%d-%d", userID, time.Now().Unix())
		paymentURL, err := u.paymentClient.CreateInvoice(ctx, externalID, user.Email, totalCost)
		if err != nil {
			return nil, err
		}

		rental.Status = "pending_payment"
		payment.Status = "pending"
		payment.PaymentURL = paymentURL
		payment.ExternalID = externalID
	}
	if err := u.repo.Create(ctx, rental, payment); err != nil {
		return nil, err
	}
	return toRentalResponse(rental, payment), nil
}
	
func (u *rentalUsecase) UpdateStatus(ctx context.Context, rentalID uint, req httpmodel.ReturnRentalRequest) (*httpmodel.RentalResponse, error) {
	if rentalID <= 0 {
		return nil, model.ErrInvalidInput
	}

	rental, err := u.repo.UpdateStatus(ctx, rentalID, req.Items)
	if err != nil {
		return nil, err
	}

	return toRentalResponse(rental, nil), nil
}
	
func (u *rentalUsecase) GetByUserID(ctx context.Context, userID uint) ([]httpmodel.RentalResponse, error) {
	rentals, err := u.repo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	res := make([]httpmodel.RentalResponse, 0, len(rentals))
	for itm := range rentals {
		res = append(res, *toRentalResponse(&rentals[itm], nil))
	}
	return res, nil
}