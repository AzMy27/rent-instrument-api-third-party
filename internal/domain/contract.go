package domain

import (
	"context"
	"project-rental-alat-musik/internal/model/entity"
	httpmodel "project-rental-alat-musik/internal/model/http"
)

//  ======== Repository ========
type UserRepository interface {
	Create(ctx context.Context, user *entity.User) error 
	GetByEmail(ctx context.Context, email string) (*entity.User, error)
	GetByID(ctx context.Context, id uint) (*entity.User, error)
}

type InstrumentRepository interface {
	Create(ctx context.Context, instrument *entity.Instrument) error
	GetAll(ctx context.Context) ([]entity.Instrument, error)
	GetByID(ctx context.Context, id uint) (*entity.Instrument, error)
	Update(ctx context.Context, instrument *entity.Instrument) error
	Delete(ctx context.Context, id uint) error
	Repair(ctx context.Context, id uint, quantity int) (*entity.Instrument, error)
}

type RentalRepository interface {
	Create(ctx context.Context, rental *entity.Rental, payment *entity.Payment) error
	UpdateStatus(ctx context.Context, rentalID uint, items []httpmodel.ReturnItemCondition) (*entity.Rental, error) 
	GetByUserID(ctx context.Context, userID uint) ([]entity.Rental, error)
}

type TopupRepository interface {
	Create(ctx context.Context, topup *entity.Topup) error
	GetByExternalID(ctx context.Context, externalID string) (*entity.Topup, error)
	Confirm(ctx context.Context, topup *entity.Topup) error
}

type PaymentRepository interface {
	GetByExternalID(ctx context.Context, externalID string) (*entity.Payment, error)
	Confirm(ctx context.Context, payment *entity.Payment) error
}

//  ======== 3rd Party Client ========
type PaymentClient interface {
	CreateInvoice(ctx context.Context, externalID, email string, amount float64) (string, error) 
	GetInvoiceStatus(ctx context.Context, externalID string) (string, error)
}

//  ======== Usecase ========
type UserUsecase interface {
	Register(ctx context.Context, req httpmodel.RegisterRequest) (*httpmodel.RegisterResponse, error)
	Login(ctx context.Context, req httpmodel.LoginRequest) (*httpmodel.LoginResponse, error)
	GetProfile(ctx context.Context, id uint) (*httpmodel.UserResponse, error)
}

type InstrumentUsecase interface {
	Create(ctx context.Context, req httpmodel.InstrumentRequest) (*httpmodel.InstrumentResponse, error)
	GetAll(ctx context.Context) ([]httpmodel.InstrumentResponse, error)
	GetByID(ctx context.Context, id uint) (*httpmodel.InstrumentResponse, error)
	Update(ctx context.Context, id uint, req httpmodel.InstrumentRequest) (*httpmodel.InstrumentResponse, error)
	Delete(ctx context.Context, id uint) error
	Repair(ctx context.Context, id uint, req httpmodel.RepairInstrumentRequest) (*httpmodel.InstrumentResponse, error)
}

type RentalUsecase interface {
	Create(ctx context.Context, userID uint, req httpmodel.RentalRequest) (*httpmodel.RentalResponse, error) 
	UpdateStatus(ctx context.Context, rentalID uint, req httpmodel.ReturnRentalRequest) (*httpmodel.RentalResponse, error)
	GetByUserID(ctx context.Context, userID uint) ([]httpmodel.RentalResponse, error)
}

type TopupUsecase interface {
	Create(ctx context.Context, userID uint, req httpmodel.TopupRequest) (*httpmodel.TopupResponse, error)
	CheckStatus(ctx context.Context, userID uint, externalID string) (*httpmodel.TopupResponse, error)
}


type PaymentUsecase interface {
	CheckStatus(ctx context.Context, userID uint, externalID string) (*httpmodel.PaymentResponse, error)
}
//  ======== Handler ========
