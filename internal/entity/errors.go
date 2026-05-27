package entity

import "errors"

var (
	// General
	ErrNotFound = errors.New("resource not found")
	ErrConflict = errors.New("resource already exists")
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden = errors.New("forbidden")
	ErrBadRequest = errors.New("bad request")

	// Auth
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrTokenExpired = errors.New("token expired")
	ErrTokenInvalid = errors.New("token invalid")

	// Stock
	ErrInsufficientStock = errors.New("insufficient stock")
	ErrStockNegative = errors.New("stock cannot be negative")
)