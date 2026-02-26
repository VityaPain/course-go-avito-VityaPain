package orderstatusfactory

import "context"

type orderStatusFactory interface {
	Handle(ctx context.Context, orderID string) error
}
