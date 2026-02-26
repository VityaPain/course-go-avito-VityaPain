package cursor

import (
	"context"
	"fmt"
	"log"
	"time"

	"go.uber.org/zap"

	orderGateway "service-courier/internal/gateway/orders"
	delivery "service-courier/internal/handlers/delivery"
	"service-courier/internal/middleware/logging"
	deliveryModel "service-courier/internal/model/delivery"
)

type CursorWorker struct {
	cursorRepository CursorRepository
	orderGateway     orderGateway.OrdersProvider
	delivery         delivery.DeliveryUseCase
	interval         time.Duration
	cursorName       string

	logger logging.LoggerInterface
}

func NewCursorUseCase(c CursorRepository, o orderGateway.OrdersProvider, d delivery.DeliveryUseCase, i time.Duration, cn string, l logging.LoggerInterface) *CursorWorker {
	return &CursorWorker{
		cursorRepository: c,
		orderGateway:     o,
		delivery:         d,
		interval:         i,
		cursorName:       cn,
		logger:           l,
	}
}

func (w *CursorWorker) Run(ctx context.Context) error {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	cursor, err := w.cursorRepository.Get(ctx, w.cursorName)
	if err != nil {
		w.logger.Error("failed to get cursor", zap.Error(err), zap.String("cusrsor name", w.cursorName))
		return fmt.Errorf("failed to get cursor: %w", err)
	}

	for {
		select {
		case <-ticker.C:
			orders, err := w.orderGateway.GetOrders(ctx, cursor)
			if err != nil {
				continue
			}

			maxCursor := cursor

			for _, order := range orders {
				_, err := w.delivery.AssignCourier(ctx, &deliveryModel.DeliveryRequest{OrderId: order.ID})

				if err != nil {
					continue
				}

				if order.CreatedAt.After(cursor) {
					maxCursor = order.CreatedAt
				}
			}

			if maxCursor.After(cursor) {
				if err := w.cursorRepository.Save(ctx, w.cursorName, maxCursor); err != nil {
					w.logger.Error("failed to save cursor", zap.Error(err), zap.String("cusrsor name", w.cursorName))
					continue
				}
				cursor = maxCursor
			}

		case <-ctx.Done():
			log.Println("cursor worker stopped")
			return nil
		}
	}
}
