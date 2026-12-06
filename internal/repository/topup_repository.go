package repository

import (
	"context"
	"errors"
	"project-rental-alat-musik/internal/domain"
	"project-rental-alat-musik/internal/model"
	"project-rental-alat-musik/internal/model/entity"

	"gorm.io/gorm"
)

type topupRepository struct {
	db *gorm.DB
}

func NewTopupRepository(db *gorm.DB) domain.TopupRepository {
	return &topupRepository{db: db}
}

func (r *topupRepository) Create(ctx context.Context, topup *entity.Topup) error {
	return r.db.WithContext(ctx).Create(topup).Error
}
	
func (r *topupRepository) GetByExternalID(ctx context.Context, externalID string) (*entity.Topup, error) {
	var topup entity.Topup
	if err := r.db.WithContext(ctx).Where("external_id = ?", externalID).First(&topup).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	return &topup, nil
}
	
func (r *topupRepository) Confirm(ctx context.Context, topup *entity.Topup) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Update status topup
		if err := tx.Model(&entity.Topup{}).Where("id = ?", topup.ID).Update("status", "paid").Error; err != nil {
			return err
		}

		// 2. Ambil data user
		var user entity.User
		if err := tx.First(&user, topup.UserID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return model.ErrNotFound
			}
			return err
		}
		// 3. Menambahkan saldo
		return tx.Model(&entity.User{}).Where("id = ?", topup.UserID).Update("deposit_amount", user.DepositAmount+topup.Amount).Error
	})
}