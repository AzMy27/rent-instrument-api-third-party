package entity

import "time"

type Payment struct {
	ID            uint       `json:"id" gorm:"primaryKey"`
	RentalID      uint       `json:"rental_id" gorm:"not null"`
	UserID        uint       `json:"user_id" gorm:"not null"`
	PaymentMethod string    `json:"payment_method" gorm:"not null"`
	Amount        float64   `json:"amount" gorm:"not null"`
	Status        string    `json:"status" gorm:"not null"`
	PaymentURL    string    `json:"payment_url"`
	ExternalID    string    `json:"external_id"`
	CreatedAt     time.Time `json:"created_at"`
}