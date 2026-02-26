package deliverytimefactory

import (
	"fmt"

	constants "service-courier/internal/model/delivery"
)

type DeliveryTimeFactory struct{}

func NewDeliveryTimeFactory() *DeliveryTimeFactory {
	return &DeliveryTimeFactory{}
}

func (f DeliveryTimeFactory) CreateFactory(t string) (deliveryTimeStrategy, error) {
	switch t {
	case constants.TransportOnFoot:
		return OnFootStrategy{}, nil
	case constants.TransportScooter:
		return ScooterStrategy{}, nil
	case constants.TransportCar:
		return CarStrategy{}, nil
	default:
		return nil, fmt.Errorf("unknown transport type: %s", t)
	}
}
