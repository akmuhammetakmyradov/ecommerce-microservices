package constants

import (
	"errors"
	"time"
)

var ErrNotFound = errors.New("not found")
var ErrInvalidSKU = errors.New("invalid sku")
var ErrNotRowAffected = errors.New("not row affected")
var ErrAlreadyAdded = errors.New("already added")
var ErrDbFail = errors.New("db failure")

const (
	InternalServerErrMessage = "Something went wrong in server!"
	ServerTimeout            = 5 * time.Second
	ReadHeaderTimeout        = 5 * time.Second
	WriteTimeout             = 10 * time.Second
	IdleTimeout              = 60 * time.Second
)
