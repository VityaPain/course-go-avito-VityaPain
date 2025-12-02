//go:generate mockgen -source=contract.go -destination=./mocks/repo_mock.go -package=mocks
package courier

import (
	"context"
	model "service-courier/internal/model/courier"
)


type CourierRepository interface {
	GetOneById(ctx context.Context, id int) (*model.CourierDB, error)
	GetAll(ctx context.Context) ([]model.CourierDB, error)
	Create(ctx context.Context, courier *model.CourierDB) (int, error)
    Update(ctx context.Context, req *model.CourierDB) error
	Delete(ctx context.Context, id int) error
	ReleaseExpired(ctx context.Context) error
	GetFree(ctx context.Context) (*model.CourierDB, error)
}