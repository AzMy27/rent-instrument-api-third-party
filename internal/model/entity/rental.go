package entity

import "time"

type Rental struct {
	ID           uint       `json:"id" gorm:"primaryKey;not null"`
	UserID       uint       `json:"user_id" gorm:"not null"`
	TotalCost    float64   `json:"total_cost" gorm:"not null"`
	Status       string    `json:"status" gorm:"not null"`
	RentalAt    time.Time `json:"rental_at" gorm:"autoCreateTime"`
	ReturnAt    *time.Time  `json:"return_at"`
	
	Items []RentalItem `json:"items" gorm:"foreignKey:RentalID"`
}