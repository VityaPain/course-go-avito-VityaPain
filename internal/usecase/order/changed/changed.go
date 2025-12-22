package changed

import (
	"context"
	"errors"
	"fmt"
	orderGateway "service-courier/internal/gateway/orders"
	handler "service-courier/internal/handlers/delivery"
	model "service-courier/internal/model/order"
	orderstatusfactory "service-courier/internal/usecase/order/changed/order_status_factory"
)

type Usecase struct {
	deliveryUseCase handler.DeliveryUseCase
	orderGateway orderGateway.OrdersProvider

}

func NewUsecase(uc handler.DeliveryUseCase, o orderGateway.OrdersProvider) *Usecase {
	return &Usecase{
		deliveryUseCase: uc,
		orderGateway: o,
	}
}

func (u *Usecase) ProccessOrder(ctx context.Context, order model.Order) error {
	if err := u.checkAvailabilityOrder(ctx, order.ID, order.Status); err != nil {
		return err
	}

	factory := orderstatusfactory.NewOrderStatusFactory(u.deliveryUseCase)
	strategy, err := factory.CreateFactory(order.Status)
	if err != nil {
		return err
	}

	return strategy.Handle(ctx, order.ID)
}

func (u *Usecase) checkAvailabilityOrder(
	ctx context.Context,
	orderID string,
	expectedStatus model.OrderStatus,
) error {
	o, err := u.orderGateway.GetOrderById(ctx, orderID)
	if err != nil {
		return fmt.Errorf("get order by id failed: %w", err)
	}

	if o.Status != expectedStatus {
		return errors.New("order status is not available")
	}

	return nil
}
