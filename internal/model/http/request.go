package httpmodel

type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type InstrumentRequest struct {
	Name     string  `json:"name"`
	Category string  `json:"category"`
	Stock    int     `json:"stock"`
	Cost     float64 `json:"cost"`
}

type RentalItemRequest struct {
	InstrumentID uint `json:"instrument_id" example:"1"`
	Quantity     int  `json:"quantity" example:"2"`
	RentalDays   int  `json:"rental_days" example:"3"`
}

type RentalRequest struct {
	PaymentMethod string `json:"payment_method" example:"xendit"`
	Items []RentalItemRequest `json:"items"`
}

type ReturnItemCondition struct {
	RentalItemID uint `json:"rental_item_id" example:"1"`
	Condition string `json:"condition" example:"damaged"`
	DamagedFee float64 `json:"damaged_fee" example:"200000"`
}

type ReturnRentalRequest struct {
	Items []ReturnItemCondition `json:"items"`
}

type RepairInstrumentRequest struct {
	Quantity int `json:"quantity" example:"1"`
}

type TopupRequest struct {
	Amount float64 `json:"amount" example:"100000"`
}