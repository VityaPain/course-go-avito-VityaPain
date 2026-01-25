//go:generate mockgen -source=contract.go -destination=./mocks/uc_mock.go -package=mocks
package delivery

import (
	"context"

	modelDelivery "service-courier/internal/model/delivery"
)

type DeliveryUseCase interface {
	AssignCourier(ctx context.Context, r *modelDelivery.DeliveryRequest) (*modelDelivery.Delivery, error)
	UnassignCourier(ctx context.Context, r *modelDelivery.DeliveryRequest) (*modelDelivery.UnassignCourierResponce, error)
	CompleteDelivery(ctx context.Context, req *modelDelivery.DeliveryRequest) error
}
