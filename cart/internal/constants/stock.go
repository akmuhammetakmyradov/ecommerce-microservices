package constants

import "errors"

var (
	ErrNotFound           = errors.New("not found")
	ErrNotRowAffected     = errors.New("not row affected")
	ErrInvalidSKU         = errors.New("invalid sku")
	ErrInvalidCount       = errors.New("count must be greater than 0")
	ErrInvalidUserID      = errors.New("userID must be greater than 0")
	ErrInsufficientStocks = errors.New("insufficient stocks")
)

const (
	InternalServerErrMessage = "Something went wrong in server!"
)
