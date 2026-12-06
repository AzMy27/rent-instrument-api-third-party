package httpmodel

import "time"

type UserResponse struct {
	ID            uint    `json:"id" example:"1"`
	Email         string  `json:"email" example:"azmi@example.com"`
	DepositAmount float64 `json:"deposit_amount" example:"0"`
	Role string `json:"role" example:"costumer"`
}

type RegisterResponse struct {
	Message string       `json:"message" example:"register success"`
	User    UserResponse `json:"user"`
}

type LoginResponse struct {
	Message string `json:"message" example:"login success"`
	Token   string `json:"token"`
}

type InstrumentResponse struct {
	ID       uint    `json:"id" example:"1"`
	Name     string  `json:"name" example:"Fender Stratocaster"`
	Category string  `json:"category" example:"gitar"`
	Stock    int     `json:"stock" example:"3"`
	Cost     float64 `json:"cost" example:"250000"`
	DamagedStock int `json:"damaged_stock" example:"0"`
	Condition string `json:"condition" example:"damaged"`
}

type RentalItemResponse struct {
	ID uint `json:"id" example:"1"`
	InstrumentID uint      `json:"instrument_id" example:"1"`
	InstrumentName string `json:"instrument_name" example:"seruling"`
	Quantity     int       `json:"quantity" example:"1"`
	RentalDays   int       `json:"rental_days" example:"3"`
	Subtotal float64 `json:"subtotal"  example:"600000"`
	ReturnCondition *string `json:"return_condition"`
	DamagedFee float64 `json:"damaged_fee" example:"0"`
}

type PaymentResponse struct {
	ID uint `json:"id" example:"1"`
	RentalID uint `json:"rental_id" example:"1"`
	PaymentMethod string `json:"payment_method" example:"xendit"`
	Amount float64 `json:"amount" example:"200000"`
	Status       string    `json:"status" example:"booked"`
	PaymentURL      string    `json:"payment_url"`
	ExternalID       string    `json:"external_id"`
}

type RentalResponse struct {
	ID           uint      `json:"id" example:"1"`
	TotalCost    float64   `json:"total_cost" example:"250000"`
	PaymentMethod string `json:"payment_method" example:"xendit"`
	Status       string    `json:"status" example:"booked"`
	RentalAt     time.Time `json:"rental_at"`
	ReturnAt     *time.Time `json:"return_at"`
	Items []RentalItemResponse `json:"items"`
	Payment *PaymentResponse `json:"payment,omitempty"`
}

type RentProductResponse struct {
	Message string         `json:"message" example:"rental success"`
	Rental  RentalResponse `json:"rental"`
}

type TopupResponse struct {
	Message    string  `json:"message" example:"topup created"`
	TopupID    uint    `json:"topup_id" example:"1"`
	Amount     float64 `json:"amount" example:"100000"`
	Status     string  `json:"status" example:"pending"`
	PaymentURL string  `json:"payment_url"`
	ExternalID string  `json:"external_id" example:"TOPUP-1-1733190000"`
}

type SuccessResponse struct {
	Message string `json:"message" example:"success"`
}

type ErrorResponse struct {
	Message string `json:"message" example:"error message"`
}