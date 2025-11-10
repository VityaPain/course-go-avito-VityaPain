package handlers

import (
	"context"
	"service-courier/internal/model"
)


type CourierRepository interface {
	GetOneById(ctx context.Context, id int) (*model.CourierDB, error)
	GetAll(ctx context.Context) ([]model.CourierDB, error)
	Create(ctx context.Context, courier *model.CourierDB) (int, error)
	Update(ctx context.Context, courier *model.CourierDB) error
	Delete(ctx context.Context, id int) error
}