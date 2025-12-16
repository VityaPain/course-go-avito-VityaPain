package orders

import (
	"context"
	"errors"
	"fmt"
	model "service-courier/internal/model/order"
	orderspb "service-courier/proto/orders"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"
)


type Gateway struct {
	client OrderGateway
}

func NewGateway(g OrderGateway) *Gateway {
	return &Gateway{
		client: g,
	}
}

func (g *Gateway) GetOrders(ctx context.Context, from time.Time) ([]model.GetOrderModel, error) {
	out, err := g.client.GetOrders(ctx, &orderspb.GetOrdersRequest{
		From: timestamppb.New(from),
	})
	if err != nil {
		return nil, fmt.Errorf("get orders failed: %v", err)
	}

	var orders = mapOrders(out.Orders)

	return orders, nil
}

func (g *Gateway) GetOrderById(ctx context.Context, id string) (model.Order, error) {
	out, err := g.client.GetOrderById(ctx, &orderspb.GetOrderByIdRequest{
		Id: id,
	})

	if err != nil {
		return model.Order{}, fmt.Errorf("get order failed: %v", err)
	}
	if out == nil {
		return model.Order{}, errors.New("get order failed: out is nil")
	}

	return model.Order{
		ID: out.Order.Id,
		UserID: out.Order.UserId,
		OrderNumber: out.Order.OrderNumber,
		FIO: out.Order.Fio,
		RestaurantID: out.Order.RestaurantId,
		Items: mapItems(out.Order.Items),
		TotalPrice: out.Order.TotalPrice,
		Address: mapDeliveryAddress(out.Order.Address),
		Status: model.OrderStatus(out.Order.Status),
		CreatedAt: out.Order.CreatedAt.AsTime(),
		UpdatedAt: out.Order.UpdatedAt.AsTime(),
		EstimatedDelivery: out.Order.EstimatedDelivery.AsTime(),
		IsDeleted: false,
	}, nil
}

// mapOrders маппит заказы в формат {ID, CreatedAt}
func mapOrders(orders []*orderspb.Order) []model.GetOrderModel {
	items := make([]model.GetOrderModel, 0, len(orders))
	for _, item := range orders {
		if item == nil {
			continue
		}

		items = append(items, model.GetOrderModel{
			ID: item.Id,
			CreatedAt: item.CreatedAt.AsTime(),
		})
	}

	return items
}

func mapItems(pbItems []*orderspb.Item) []model.Item {
    items := make([]model.Item, 0, len(pbItems))

    for _, pbItem := range pbItems {
        if pbItem == nil {
            continue
        }

        items = append(items, model.Item{
            Name:     pbItem.Name,
            Quantity: int(pbItem.Quantity),
            Price:    int(pbItem.Price),
        })
    }

    return items
}

func mapDeliveryAddress(pbAddr *orderspb.DeliveryAddress) model.DeliveryAddress {
    return model.DeliveryAddress{
        Street:    pbAddr.Street,
        House:     pbAddr.House,
        Apartment: pbAddr.Apartment,
        Floor:     pbAddr.Floor,
        Comment:   pbAddr.Comment,
    }
}

