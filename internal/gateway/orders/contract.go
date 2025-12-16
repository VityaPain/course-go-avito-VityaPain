package orders

import (
	"context"
	"time"

	model "service-courier/internal/model/order"
	orderspb "service-courier/proto/orders"

	"google.golang.org/grpc"
)

type OrderGateway interface {
	GetOrders(ctx context.Context, in *orderspb.GetOrdersRequest, opts ...grpc.CallOption) (*orderspb.GetOrdersResponse, error)
	GetOrderById(ctx context.Context, in *orderspb.GetOrderByIdRequest, opts ...grpc.CallOption) (*orderspb.GetOrderByIdResponse, error)
}

type OrdersProvider interface {
	GetOrders(ctx context.Context, from time.Time) ([]model.GetOrderModel, error)
	GetOrderById(ctx context.Context, id string) (model.Order, error)
}