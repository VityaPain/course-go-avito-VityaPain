package courier

import "errors"

var (
	ErrInvalidID             = errors.New("invalid id")
	ErrMissingRequiredFields = errors.New("missing required fields")
	ErrInvalidPhone          = errors.New("invalid phone")
	ErrPhoneExists           = errors.New("courier with this phone already exists")
	ErrCourierNotFound       = errors.New("courier not found")
	ErrFreeCourierNotFound   = errors.New("free courier not found")
)
