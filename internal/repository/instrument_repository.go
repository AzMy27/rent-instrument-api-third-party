package repository

import (
	"context"
	"errors"
	"project-rental-alat-musik/internal/domain"
	"project-rental-alat-musik/internal/model"
	"project-rental-alat-musik/internal/model/entity"

	"gorm.io/gorm"
)

type instrumentRepository struct {
	db *gorm.DB
}

func NewInstrumentRepository(db *gorm.DB) domain.InstrumentRepository {
	return &instrumentRepository{db: db}
}

func (r *instrumentRepository) Create(ctx context.Context, instrument *entity.Instrument) error {
	if err := r.db.WithContext(ctx).Create(instrument).Error; err != nil {
		return err
	}
	return nil
}
func (r *instrumentRepository) GetAll(ctx context.Context) ([]entity.Instrument, error) {
	var instruments []entity.Instrument
	if err := r.db.WithContext(ctx).Order("id asc").Find(&instruments).Error; err != nil {
		return nil, err
	}
	return instruments, nil
}

func (r *instrumentRepository) GetByID(ctx context.Context, id uint) (*entity.Instrument, error) {
	var instrument entity.Instrument
	if err := r.db.WithContext(ctx).First(&instrument, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	return &instrument, nil
}

func (r *instrumentRepository) Update(ctx context.Context, instrument *entity.Instrument) error {
	if err := r.db.WithContext(ctx).Save(instrument).Error; err != nil {
		return err
	}
	return nil
}

func (r *instrumentRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&entity.Instrument{}, id).Error
} 


func (r *instrumentRepository) Repair(ctx context.Context, id uint, quantity int) (*entity.Instrument, error) {
	var instrument entity.Instrument
	if err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. ambil data alat musik dari DB
		if err := tx.First(&instrument, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return model.ErrNotFound
			}
			return err
		}

		// 2. pindahin jumlah unit yang sudah selesai diservis dari DamagedStock ke Stock siap sewa
		if instrument.DamagedStock < quantity {
			return model.ErrInvalidInput
		}
		instrument.DamagedStock -= quantity

		instrument.Stock += quantity
		if instrument.DamagedStock == 0 {
			instrument.Condition = "good"
		}

		if err := tx.Save(&instrument).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return &instrument, nil
}