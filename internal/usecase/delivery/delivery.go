package delivery

import (
	"context"
	"errors"
	"time"

	model "service-courier/internal/model/courier"
	"service-courier/internal/model/delivery"
	repoCourier "service-courier/internal/repository/courier"
	deliverytimefactory "service-courier/internal/usecase/delivery/delivery_time_factory"
)

type TransportType string

type DeliveryUseCase struct {
	deliveryRepository deliveryRepository
	courierRepository  сourierRepository
	tm                 txManager
}

func NewDeliveryUseCase(deliveryRepository deliveryRepository, courierRepository сourierRepository, tm txManager) *DeliveryUseCase {
	return &DeliveryUseCase{deliveryRepository: deliveryRepository, courierRepository: courierRepository, tm: tm}
}

func (u *DeliveryUseCase) AssignCourier(ctx context.Context, req *delivery.DeliveryRequest) (*delivery.Delivery, error) {
	courier, err := u.courierRepository.GetFree(ctx)

	if err != nil {
		if errors.Is(err, repoCourier.ErrFreeCourierNotFound) {
			return nil, ErrFreeCourierNotFound
		}
		return nil, err
	}

	factory := deliverytimefactory.NewDeliveryTimeFactory()
	strategy, err := factory.CreateFactory(courier.TransportType)
	if err != nil {
		return nil, err
	}

	deliveryDB := &delivery.DeliveryDB{
		OrderId:          req.OrderId,
		CourierId:        courier.ID,
		AssignedAt:       time.Now(),
		DeliveryDeadline: strategy.Deadline(),
	}

	// транзакция
	err = u.tm.InTransaction(ctx, nil, func(dbContext context.Context) error {
		_, err := u.deliveryRepository.Assign(ctx, deliveryDB)

		if err != nil {
			return nil
		}

		err = u.courierRepository.UpdateStatus(dbContext, []int{courier.ID}, string(model.BusyStatus))

		if err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	d := &delivery.Delivery{
		ID:               deliveryDB.ID,
		OrderId:          deliveryDB.OrderId,
		CourierId:        deliveryDB.CourierId,
		DeliveryDeadline: deliveryDB.DeliveryDeadline,
		TransportType:    courier.TransportType,
	}

	return d, nil
}

func (u *DeliveryUseCase) UnassignCourier(ctx context.Context, req *delivery.DeliveryRequest) (*delivery.UnassignCourierResponce, error) {
	var res delivery.UnassignCourierResponce
	err := u.tm.InTransaction(ctx, nil, func(dbContext context.Context) error {
		dbRes, dbErr := u.deliveryRepository.Unassign(dbContext, req.OrderId)
		if dbErr != nil {
			return dbErr
		}

		res = delivery.UnassignCourierResponce{
			CourierId: dbRes.CourierId,
			OrderId:   dbRes.OrderId,
		}

		dbErr = u.courierRepository.UpdateStatus(dbContext, []int{dbRes.CourierId}, string(model.AvailableStatus))
		if dbErr != nil {
			return dbErr
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &res, nil
}

func (u *DeliveryUseCase) CompleteDelivery(ctx context.Context, req *delivery.DeliveryRequest) error {
	err := u.tm.InTransaction(ctx, nil, func(dbContext context.Context) error {
		dbRes, err := u.deliveryRepository.GetOneById(ctx, req.OrderId)

		if err != nil {
			return nil
		}

		err = u.courierRepository.UpdateStatus(dbContext, []int{dbRes.CourierId}, string(model.BusyStatus))

		if err != nil {
			return err
		}

		return nil
	})

	return err
}
