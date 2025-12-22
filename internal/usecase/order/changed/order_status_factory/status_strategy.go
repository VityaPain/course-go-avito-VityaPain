package orderstatusfactory

import (
	"context"
	"fmt"
	handler "service-courier/internal/handlers/delivery"
	"service-courier/internal/model/delivery"
)

type CreatedStrategy struct {
	usecase handler.DeliveryUseCase
}

type CanceledStrategy struct {
	usecase handler.DeliveryUseCase
}

type CompletedStrategy struct {
	usecase handler.DeliveryUseCase
}

func (s CreatedStrategy) Handle(ctx context.Context, orderID string) error {
	fmt.Print("\n ASSIGN ", orderID, "\n")
	_, err := s.usecase.AssignCourier(ctx, &delivery.DeliveryRequest{
		OrderId: orderID,
	})

	return err
}

func (s CanceledStrategy) Handle(ctx context.Context, orderID string) error {
	_, err := s.usecase.UnassignCourier(ctx, &delivery.DeliveryRequest{
		OrderId: orderID,
	})

	return err
}

func (s CompletedStrategy) Handle(ctx context.Context, orderID string) error {
	err := s.usecase.CompleteDelivery(ctx, &delivery.DeliveryRequest{
		OrderId: orderID,
	})

	return err
}