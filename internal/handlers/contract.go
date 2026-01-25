package handlers

import (
	"context"

	modelCourier "service-courier/internal/model/courier"
	modelDelivery "service-courier/internal/model/delivery"
)

type CourierUseCase interface {
	GetCourier(ctx context.Context, id int) (*modelCourier.Courier, error)
	GetCouriers(ctx context.Context) ([]modelCourier.Courier, error)
	CreateCourier(ctx context.Context, courier *modelCourier.CourierCreateRequest) (int, error)
	UpdateCourier(ctx context.Context, courier *modelCourier.CourierUpdateRequest) error
	DeleteCourier(ctx context.Context, id int) error
}

type DeliveryUseCase interface {
	AssignCourier(ctx context.Context, r *modelDelivery.DeliveryRequest) (*modelDelivery.Delivery, error)
	UnassignCourier(ctx context.Context, r *modelDelivery.DeliveryRequest) (*modelDelivery.UnassignCourierResponce, error)
	CompleteDelivery(ctx context.Context, r *modelDelivery.DeliveryRequest) error
}
