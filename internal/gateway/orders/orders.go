package orders

import (
	"context"
	"errors"
	"fmt"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	"service-courier/internal/metrics"
	model "service-courier/internal/model/order"
	orderspb "service-courier/proto/orders"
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
	var out *orderspb.GetOrdersResponse

	err := retry(ctx, 5, 150*time.Millisecond, func() error {
		var err error
		out, err = g.client.GetOrders(ctx, &orderspb.GetOrdersRequest{
			From: timestamppb.New(from),
		})
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("get orders failed: %w", err)
	}

	return mapOrders(out.Orders), nil
}

func (g *Gateway) GetOrderById(ctx context.Context, id string) (model.Order, error) {
	var out *orderspb.GetOrderByIdResponse

	err := retry(ctx, 5, 150*time.Millisecond, func() error {
		var err error
		out, err = g.client.GetOrderById(ctx, &orderspb.GetOrderByIdRequest{
			Id: id,
		})
		return err
	})

	if err != nil {
		return model.Order{}, fmt.Errorf("get order failed: %w", err)
	}

	if out == nil || out.Order == nil {
		return model.Order{}, errors.New("get order failed: out is nil")
	}

	return model.Order{
		ID:        out.Order.Id,
		Status:    model.OrderStatus(out.Order.Status),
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
			ID:        item.Id,
			CreatedAt: item.CreatedAt.AsTime(),
			Status:    model.OrderStatus(item.Status),
		})
	}

	return items
}

// retry реализует повтор запроса с экспоненциальной задержкой
func retry(ctx context.Context, maxAttemps int, baseDelay time.Duration, f func() error) error {
	var lastError error

	for i := range maxAttemps {
		if err := f(); err != nil {
			lastError = err

			if !isRetryableError(err) {
				return err
			}

			if i == maxAttemps-1 {
				break
			}

			metrics.GatewayRetries.Inc()

			delay := baseDelay * time.Duration(1<<i)

			select {
			case <-time.After(delay):
			case <-ctx.Done():
				return ctx.Err()
			}

			continue
		}

		return nil
	}

	return lastError
}

// isRetryableError проверяет по статусу запроса, можно ли сделать ретрай
func isRetryableError(err error) bool {
	st, ok := status.FromError(err)
	if !ok {
		return false
	}

	switch st.Code() {
	case codes.ResourceExhausted,
		codes.Unavailable,
		codes.DeadlineExceeded:
		return true
	default:
		return false
	}
}
