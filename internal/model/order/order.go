package order

import "time"

type OrderStatus string

const (
	OrderStatusPending    OrderStatus = "pending"
	OrderStatusConfirmed  OrderStatus = "confirmed"
	OrderStatusCooking    OrderStatus = "cooking"
	OrderStatusDelivering OrderStatus = "delivering"
	OrderStatusDelivered  OrderStatus = "delivered"
	OrderStatusCanceled   OrderStatus = "canceled"
	OrderStatusDeleted    OrderStatus = "deleted"
	OrderStatusCreated    OrderStatus = "created"
	OrderStatusUpdated    OrderStatus = "updated"
	OrderStatusCompleted    OrderStatus = "completed"
)

type Order struct {
	ID                string
	Status            OrderStatus
	CreatedAt         time.Time
}

type OrderMessage struct {
	OrderID   string    `json:"order_id"`
	Status    OrderStatus    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}