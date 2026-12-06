package repository

import (
	"context"
	"errors"
	"project-rental-alat-musik/internal/domain"
	"project-rental-alat-musik/internal/model"
	"project-rental-alat-musik/internal/model/entity"

	"gorm.io/gorm"
)

type paymentRepository struct {
	db *gorm.DB
}

func NewPaymentRepository(db *gorm.DB) domain.PaymentRepository {
	return &paymentRepository{db: db}
}

func (r *paymentRepository) GetByExternalID(ctx context.Context, externalID string) (*entity.Payment, error) {
	var payment entity.Payment
	if err := r.db.WithContext(ctx).Where("external_id = ?", externalID).First(&payment).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, model.ErrNotFound
		}
		return nil, err
	} 
	return &payment, nil
}
	
func (r *paymentRepository) Confirm(ctx context.Context, payment *entity.Payment) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. mengubah status tagihan di tabel payments dari "pending" → "paid"
		if err := tx.Model(&entity.Payment{}).Where("id = ?", payment.ID).Update("status", "paid").Error; err != nil {
			return err
		}

		// 2. mengubah status sewa di tabel rentals dari "pending_payment" → "booked" karena uangnya sudah masuk!
		return tx.Model(&entity.Rental{}).Where("id = ?", payment.RentalID).Update("status", "booked").Error
	})
}
