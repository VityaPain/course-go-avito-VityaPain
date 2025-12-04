package delivery

import (
	"context"
	model "service-courier/internal/model/courier"
	"service-courier/internal/model/delivery"
)

type deliveryRepository interface {
	Assign(ctx context.Context, delivery *delivery.DeliveryDB) (*delivery.DeliveryDB, error)
	Unassign(ctx context.Context, orderId string) (*delivery.UnassignCourierResponce, error)
}

type сourierRepository interface {
    GetFree(ctx context.Context) (*model.CourierDB, error)
    GetOneById(ctx context.Context, id int) (*model.CourierDB, error)
    Update(ctx context.Context, c *model.CourierDB) error
}