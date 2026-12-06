package entity

import "time"

type Instrument struct {
	ID        uint    `json:"id" gorm:"primaryKey;not null"`
	Name      string `json:"name" gorm:"not null"`
	Category  string `json:"category" gorm:"not null"`
	Stock     int    `json:"stock" gorm:"not null"`
	DamagedStock int `json:"damaged_stock" gorm:"not null"`
	Cost      float64    `json:"cost" gorm:"not null"`
	Condition string `json:"condition" gorm:"not null"`
	CreatedAt time.Time `json:"created_at"`
}