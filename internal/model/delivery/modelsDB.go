package delivery

import "time"


type DeliveryDB struct {
	ID               int       `json:"id"`
	CourierId        int       `json:"courier_id"`
	OrderId          string    `json:"order_id"`
	AssignedAt       time.Time `json:"assigned_at"`
	DeliveryDeadline time.Time `json:"deadline"` 
}