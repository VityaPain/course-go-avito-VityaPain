package delivery

import (
	"context"
	"service-courier/internal/model/delivery"
	"time"
)

type deliveryRepository interface {
	Assign(ctx context.Context, delivery *delivery.DeliveryDB) (*delivery.DeliveryDB, error)
	Unassign(ctx context.Context, orderId string) (*delivery.UnassignCourierResponce, error)
}

type deliveryTimeStrategy interface {
	Deadline() time.Time
}