package entity

type RentalItem struct {
	ID           uint       `json:"id" gorm:"primaryKey;not null"`
	RentalID     uint       `json:"rental_id" gorm:"not null"`
	InstrumentID uint       `json:"instrument_id" gorm:"not null"`
	Quantity     int       `json:"quantity" gorm:"not null"`
	RentalDays   int       `json:"rental_days" gorm:"not null"`
	Subtotal    float64   `json:"subtotal" gorm:"not null"`
	ReturnCondition *string `json:"return_condition"`
	DamagedFee    float64   `json:"damaged_fee" gorm:"not null"`

	Instrument Instrument `json:"instrument" gorm:"foreignKey:InstrumentID"`
}