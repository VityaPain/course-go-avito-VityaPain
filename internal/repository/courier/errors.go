package courier

import "errors"

var (
	ErrPhoneExists         = errors.New("courier with this phone already exists")
	ErrCourierNotFound     = errors.New("courier not found")
	ErrFreeCourierNotFound = errors.New("free courier not found")
)
