package delivery

import (
	"context"
	"errors"
	"fmt"
	model "service-courier/internal/model/courier"
	"service-courier/internal/model/delivery"
	repoCourier "service-courier/internal/repository/courier"
	repoDelivery "service-courier/internal/repository/delivery"
	s "service-courier/internal/usecase/courier"
	"time"
)

type TransportType string

type DeliveryUseCase struct {
	deliveryRepository deliveryRepository
	courierRepository s.CourierRepository
}

func NewDeliveryUseCase(deliveryRepository deliveryRepository, courierRepository s.CourierRepository) *DeliveryUseCase {
	return &DeliveryUseCase{deliveryRepository: deliveryRepository, courierRepository: courierRepository}
}

type DeliveryTimeFactory struct{}

func (f DeliveryTimeFactory) createFactory(t string) (deliveryTimeStrategy, error) {
	switch t {
	case "on_foot":
		return OnFootStrategy{}, nil
	case "scooter":
		return ScooterStrategy{}, nil
	case "car":
		return CarStrategy{}, nil
	default:
		return nil, fmt.Errorf("unknown transport type: %s", t)
	}
}

func (u *DeliveryUseCase) AssignCourier(ctx context.Context, req *delivery.DeliveryRequest) (*delivery.Delivery, error) {
	courier, err := u.courierRepository.GetFree(ctx)

	if err != nil {
		if errors.Is(err, repoCourier.ErrFreeCourierNotFound) {
			return nil, ErrFreeCourierNotFound
		}
		return nil, err	
	}

	factory := DeliveryTimeFactory{}
	strategy, err := factory.createFactory(courier.TransportType)
	if err != nil {
		return nil, err
	}
	
	deliveryDB := &delivery.DeliveryDB{
		OrderId:          req.OrderId,
		CourierId:        courier.ID,
		AssignedAt:       time.Now(),
		DeliveryDeadline: strategy.Deadline(),
	}

	res, err := u.deliveryRepository.Assign(ctx, deliveryDB)

	if err != nil {
		if errors.Is(err, repoDelivery.ErrOrderExists) {
			return nil, ErrOrderExists
		}
		return nil, err
	}


	c := &model.CourierDB{
		ID: courier.ID,
		Name: courier.Name,
		Phone: courier.Phone,
		Status: "busy",
		TransportType: courier.TransportType,
	}

	err = u.courierRepository.Update(ctx, c)

	if err != nil {
		return nil, err
	}

	d := &delivery.Delivery{
		ID:               res.ID,
		OrderId:          res.OrderId,
		CourierId:        res.CourierId,
		DeliveryDeadline: res.DeliveryDeadline,
		TransportType:    c.TransportType,
	}

	return d, nil
}

func (u *DeliveryUseCase) UnassignCourier(ctx context.Context, req *delivery.DeliveryRequest) (*delivery.UnassignCourierResponce, error) {
	res, err := u.deliveryRepository.Unassign(ctx, req.OrderId)

	if err != nil {
		if errors.Is(err, repoDelivery.ErrDeliveryNotFound) {
			return nil, ErrDeliveryNotFound
		}
		return nil, err
	}

	courier, err := u.courierRepository.GetOneById(ctx, res.CourierId)
	if err != nil {
		return nil, err
	}

	c := &model.CourierDB{
		ID: courier.ID,
		Name: courier.Name,
		Phone: courier.Phone,
		Status: "available",
		TransportType: courier.TransportType,
	}

	err = u.courierRepository.Update(ctx, c)
	if err != nil {
		return nil, err
	}

	return res, nil
}