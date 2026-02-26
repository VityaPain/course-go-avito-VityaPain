package delivery

import "errors"

var (
	ErrOrderExists         = errors.New("delivery with this order_id already exists")
	ErrDeliveryNotFound    = errors.New("delivery not found")
	ErrFreeCourierNotFound = errors.New("free courier not found")
)
