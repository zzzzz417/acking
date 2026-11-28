package authDomain

import "errors"

var (
	ErrServiceNotFound = errors.New("service not found")
	ErrCodeAlreadySent = errors.New("verification code already sent, please retry later")
)
