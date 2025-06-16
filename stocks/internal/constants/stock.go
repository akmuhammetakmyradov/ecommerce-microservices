package constants

import "errors"

var ErrNotFound = errors.New("not found")

const (
	InternalServerErrMessage = "Something went wrong in server!"
)
