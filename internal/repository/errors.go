package repository

import "errors"

var (
	ErrPhoneExists = errors.New("courier with this phone already exists")
	ErrCourierNotFound = errors.New("courier not found")
)