package repository

import (
	"context"
	"errors"
	"project-rental-alat-musik/internal/domain"
	"project-rental-alat-musik/internal/model"
	"project-rental-alat-musik/internal/model/entity"
	httpmodel "project-rental-alat-musik/internal/model/http"
	"time"

	"gorm.io/gorm"
)

type rentalRepository struct {
	db *gorm.DB
}

func NewRentalRepository(db *gorm.DB) domain.RentalRepository {
	return &rentalRepository{db: db}
}

func (r *rentalRepository) Create(ctx context.Context, rental *entity.Rental, payment *entity.Payment) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Biar paham alurnya
		// 1. Ambil instrument, cek stok, lalu kurangi stok
		for _, item := range rental.Items {
			var instrument entity.Instrument
			if err := tx.First(&instrument, item.InstrumentID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return model.ErrNotFound
				}
				return err
			}

			if instrument.Stock < item.Quantity {
				return model.ErrInsufficientStock
			}

			if err := tx.Model(&entity.Instrument{}).Where("id = ?", item.InstrumentID).Update("stock", instrument.Stock-item.Quantity).Error; err != nil {
				return err
			}
		}

		// 2. Cek Metode Bayar, cek saldo, lalu kurangi saldo
		if payment.PaymentMethod == "deposit" {
			var user entity.User
			if err := tx.First(&user, rental.UserID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return model.ErrNotFound
				}
				return err
			}
	
			if user.DepositAmount < rental.TotalCost {
				return model.ErrInsufficientDeposit
			}
	
			if err := tx.Model(&entity.User{}).Where("id = ?", rental.UserID).Update("deposit_amount", user.DepositAmount-rental.TotalCost).Error; err != nil {
				return err
			}
		}

		// 3. Simpan data rental, cetak nota rental
		if err := tx.Omit("Items.Instrument").Create(rental).Error; err != nil {
			return err
		}
		payment.RentalID = uint(rental.ID)
		return tx.Create(payment).Error
	})
}

func (r *rentalRepository) UpdateStatus(ctx context.Context, rentalID uint, items []httpmodel.ReturnItemCondition) (*entity.Rental, error)  {
	var rental entity.Rental
	if err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Ambil rental beserta daftar item-nya
		if err := tx.Preload("Items").First(&rental, rentalID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return model.ErrNotFound
			}
			return err
		}

		if rental.Status == "returned" {
			return model.ErrAlreadyReturn
		}
		if rental.Status == "pending_payment" {
			return model.ErrInvalidInput
		}

		// 2. Petakan kondisi dari input berdasarkan rental_item_id
		condMap := make(map[uint]httpmodel.ReturnItemCondition, len(items))
		for _, itm := range items {
			condMap[itm.RentalItemID] = itm
		}

		// 3. Cek tiap item: simpan kondisi & update stock / damaged_stock alat
		for ri := range rental.Items {
			cond, ok := condMap[rental.Items[ri].ID]
			if !ok {
				cond = httpmodel.ReturnItemCondition{
					Condition: "good",
					DamagedFee: 0,
				}
			}
			if cond.Condition != "good" && cond.Condition != "damaged" {
				return model.ErrInvalidCondition
			}

			condStr := cond.Condition

			rental.Items[ri].DamagedFee = cond.DamagedFee
			if err := tx.Model(&entity.RentalItem{}).Where("id = ?", rental.Items[ri].ID).Updates(map[string]any{
				"return_condition": condStr,
				"damaged_fee": cond.DamagedFee,
			}).Error; err != nil {
				return err
			}

			var instrument entity.Instrument
			if err := tx.First(&instrument, rental.Items[ri].InstrumentID).Error; err != nil {
				return err
			}
			if condStr == "good" {
				instrument.Stock += rental.Items[ri].Quantity
			} else {
				instrument.DamagedStock += rental.Items[ri].Quantity
				if instrument.Stock == 0 {
					instrument.Condition = "damaged"
				}
			}

			if err := tx.Save(&instrument).Error; err != nil {
				return err
			}
		}

		// 4. Update header rental jadi returned
		rental.Status = "returned"
		now := time.Now()
		rental.ReturnAt = &now
		if err := tx.Omit("Items").Save(&rental).Error; err != nil {
			return err
		}
		return tx.Preload("Items.Instrument").First(&rental, rental.ID).Error
	}); err != nil {
		return nil, err
	}
	return &rental, nil
}

func (r *rentalRepository) GetByUserID(ctx context.Context, userID uint) ([]entity.Rental, error) {
	var rentals []entity.Rental
	if err := r.db.WithContext(ctx).Preload("Items.Instrument").Where("user_id = ?", userID).Order("id desc").Find(&rentals).Error; err != nil {
		return nil, err
	}
	return rentals, nil
}