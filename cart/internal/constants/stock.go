package constants

import "errors"

var ErrNotFound = errors.New("not found")
var ErrInvalidSKU = errors.New("invalid sku")
var ErrNotRowAffected = errors.New("not row affected")

const (
	InternalServerErrMessage = "Something went wrong in server!"
)
