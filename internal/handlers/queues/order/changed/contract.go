package changed

import (
	"context"

	model "service-courier/internal/model/order"
)

type orderUseCase interface {
	ProccessOrder(ctx context.Context, order model.Order) error
}
