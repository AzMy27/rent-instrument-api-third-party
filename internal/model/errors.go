package model

import "errors"

var (
	ErrInvalidInput = errors.New("invalid input")
	ErrInvalidCredential = errors.New("invalid email or password")
	ErrEmailExists = errors.New("email already registered")
	ErrUnauthorized = errors.New("invalid access token")
	ErrForbidden = errors.New("you're not authorized to perform this action")
	ErrNotFound = errors.New("data not found")
	ErrInsufficientStock = errors.New("insufficient instrument stock")
	ErrInsufficientDeposit = errors.New("insufficient instrument deposit balance")
	ErrAlreadyReturn = errors.New("rental already returned")
	ErrTopupAlreadyPaid = errors.New("topup already paid")
	ErrPaymentAlreadyPaid = errors.New("payment already paid")
	ErrInvalidCondition   = errors.New("return condition must be good or damaged")
)