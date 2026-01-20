//go:generate mockgen -source=contract.go -destination=./mocks/repo_mock.go -package=mocks
package delivery

import (
	"context"
	model "service-courier/internal/model/courier"
	"service-courier/internal/model/delivery"
	manager "service-courier/internal/model/transaction"
)

type deliveryRepository interface {
	Assign(ctx context.Context, delivery *delivery.DeliveryDB) (*delivery.DeliveryDB, error)
	Unassign(ctx context.Context, orderId string) (*delivery.UnassignCourierResponce, error)
	GetOneById(ctx context.Context, orderId string) (*delivery.DeliveryDB, error)
}

type сourierRepository interface {
    GetFree(ctx context.Context) (*model.CourierDB, error)
	UpdateStatus(ctx context.Context, courierIDs []int, status string) error
}

type txManager interface {
	InTransaction(ctx context.Context, options *manager.TransactionOptions, fn func(context.Context) error) (err error)
}