package entity

import "time"

type Topup struct {
	ID         uint       `json:"id" gorm:"primaryKey;not null"`
	UserID     uint       `json:"user_id" gorm:"not null"`
	Amount     float64       `json:"amount" gorm:"not null"`
	Status     string    `json:"status" gorm:"not null"`
	PaymentURL string    `json:"payment_url"`
	ExternalID string    `json:"external_id"`
	CreatedAt  time.Time `json:"created_at"`
}