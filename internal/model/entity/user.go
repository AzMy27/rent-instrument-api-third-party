package entity

import "time"

type User struct {
	ID             uint     `json:"id" gorm:"primaryKey"`
	Email          string  `json:"email" gorm:"unique;not null"`
	Password       string  `json:"-" gorm:"not null"`
	DepositAmount float64 `json:"deposit_amount" gorm:"default:0;not null"`
	CreatedAt      time.Time `json:"created_at"`
	RoleID uint `json:"role_id" gorm:"default:1;not null"`
	Role Role `json:"role" gorm:"foreignKey:RoleID"`
}