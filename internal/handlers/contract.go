package handlers

import (
	"context"
	"service-courier/internal/model"
)


type CourierUseCase interface {
	GetCourier(ctx context.Context, id int) (*model.Courier, error)
	GetCouriers(ctx context.Context) ([]model.Courier, error)
	CreateCourier(ctx context.Context, courier *model.CourierCreateRequest) (int, error)
	UpdateCourier(ctx context.Context, courier *model.CourierUpdateRequest) error
	DeleteCourier(ctx context.Context, id int) error
}