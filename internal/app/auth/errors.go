package auth

import "errors"

var (
	ErrInvalidCode = errors.New("invalid or expired code")
)

