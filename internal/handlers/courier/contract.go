//go:generate mockgen -source=contract.go -destination=./mocks/uc_mock.go -package=mocks
package courier

import (
	"context"

	modelCourier "service-courier/internal/model/courier"
)

type CourierUseCase interface {
	GetCourier(ctx context.Context, id int) (*modelCourier.Courier, error)
	GetCouriers(ctx context.Context) ([]modelCourier.Courier, error)
	CreateCourier(ctx context.Context, courier *modelCourier.CourierCreateRequest) (int, error)
	UpdateCourier(ctx context.Context, courier *modelCourier.CourierUpdateRequest) error
	DeleteCourier(ctx context.Context, id int) error
}
