package application

import "errors"

var (
	ErrProductNotFound     = errors.New("product not found")
	ErrProductNameRequired = errors.New("product name is required")
	ErrProductPriceInvalid = errors.New("product price cannot be negative")
	ErrProductStockInvalid = errors.New("product stock cannot be negative")
)
