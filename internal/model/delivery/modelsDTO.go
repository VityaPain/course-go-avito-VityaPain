package delivery

import "time"

type DeliveryRequest struct {
	OrderId string `json:"order_id"`
}

type AssignCourierRequestRepository struct {
	CourierId        int       `json:"courier_id"`
	OrderId          string    `json:"order_id"`
	AssignedAt       time.Time `json:"assigned_at"`
	DeliveryDeadline time.Time `json:"deadline"`
}

type UnassignCourierResponce struct {
	CourierId int    `json:"courier_id"`
	OrderId   string `json:"order_id"`
}
