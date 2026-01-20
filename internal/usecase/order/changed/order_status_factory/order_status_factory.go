package orderstatusfactory

import (
	"fmt"
	handler "service-courier/internal/handlers/delivery"
	model "service-courier/internal/model/order"
)

type OrderStatusFactory struct {
    deliveryUsecase handler.DeliveryUseCase
}

func NewOrderStatusFactory(uc handler.DeliveryUseCase) *OrderStatusFactory {
    return &OrderStatusFactory{
        deliveryUsecase: uc,
    }
}

func (f OrderStatusFactory) CreateFactory(s model.OrderStatus) (orderStatusFactory, error) {
	switch s{
	case model.OrderStatusCreated:
        return CreatedStrategy{usecase: f.deliveryUsecase}, nil
	case model.OrderStatusCanceled:
        return CanceledStrategy{usecase: f.deliveryUsecase}, nil
	case model.OrderStatusCompleted:
        return CompletedStrategy{usecase: f.deliveryUsecase}, nil
	default:
		return nil, fmt.Errorf("unknown status: %s", s)
	}
}