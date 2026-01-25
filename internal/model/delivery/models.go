package delivery

import "time"

type Delivery struct {
	ID               int
	CourierId        int
	OrderId          string
	TransportType    string
	AssignedAt       time.Time
	DeliveryDeadline time.Time
}
