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

func (g *Gateway) GetOrders(ctx context.Context, from time.Time) ([]model.Order, error) {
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
    	return model.Order{}, err
	}
	if out == nil {
		return model.Order{}, errors.New("get order failed: out is nil")
	}

	return model.Order{
		ID: out.Order.Id,
		Status: model.OrderStatus(out.Order.Status),
		CreatedAt: out.Order.CreatedAt.AsTime(),
	}, nil
}

// mapOrders маппит заказы в формат {ID, CreatedAt, Status}
func mapOrders(orders []*orderspb.Order) []model.Order {
	items := make([]model.Order, 0, len(orders))
	for _, item := range orders {
		if item == nil {
			continue
		}

		items = append(items, model.Order{
			ID: item.Id,
			CreatedAt: item.CreatedAt.AsTime(),
			Status: model.OrderStatus(item.Status),
		})
	}

	return items
}