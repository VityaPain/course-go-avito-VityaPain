package changed

import (
	"context"
	"fmt"

	orderGateway "service-courier/internal/gateway/orders"
	handler "service-courier/internal/handlers/delivery"
	model "service-courier/internal/model/order"
	orderstatusfactory "service-courier/internal/usecase/order/changed/order_status_factory"
)

type Usecase struct {
	deliveryUseCase handler.DeliveryUseCase
	orderGateway    orderGateway.OrdersProvider
}

func NewUsecase(uc handler.DeliveryUseCase, o orderGateway.OrdersProvider) *Usecase {
	return &Usecase{
		deliveryUseCase: uc,
		orderGateway:    o,
	}
}

func (u *Usecase) ProccessOrder(ctx context.Context, order model.Order) error {
	var o, err = u.getOrderFromGateway(ctx, order.ID)

	if err != nil {
		return err
	}

	factory := orderstatusfactory.NewOrderStatusFactory(u.deliveryUseCase)
	strategy, err := factory.CreateFactory(o.Status)
	if err != nil {
		return err
	}

	return strategy.Handle(ctx, order.ID)
}

func (u *Usecase) getOrderFromGateway(ctx context.Context, orderID string) (*model.Order, error) {
	o, err := u.orderGateway.GetOrderById(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("get order by id failed: %w", err)
	}

	return &o, nil
}
