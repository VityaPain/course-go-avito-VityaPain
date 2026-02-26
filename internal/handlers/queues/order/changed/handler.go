package changed

import (
	"encoding/json"
	"log"

	"github.com/IBM/sarama"

	model "service-courier/internal/model/order"
)

type Handler struct {
	usecase orderUseCase
}

func NewHandler(u orderUseCase) *Handler {
	return &Handler{
		usecase: u,
	}
}

func (h *Handler) Setup(sarama.ConsumerGroupSession) error {
	return nil
}

func (h *Handler) Cleanup(sarama.ConsumerGroupSession) error {
	return nil
}

func (h *Handler) ConsumeClaim(sess sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for dtoMsg := range claim.Messages() {
		ctx := sess.Context()
		log.Printf("order.changed handler: received message: key=%s, value=%s, partition=%d, offset=%d\n", string(dtoMsg.Key), string(dtoMsg.Value), dtoMsg.Partition, dtoMsg.Offset)

		var msg model.OrderMessage
		err := json.Unmarshal(dtoMsg.Value, &msg)
		if err != nil {
			log.Printf("order.changed handler: received bad message: %v", err)
			sess.MarkMessage(dtoMsg, "")
			continue
		}

		switch msg.Status {
		case model.OrderStatusCreated, model.OrderStatusCanceled, model.OrderStatusCompleted:
			if err := h.usecase.ProccessOrder(ctx, model.Order{ID: msg.OrderID, Status: model.OrderStatus(msg.Status)}); err != nil {
				log.Printf("order.changed handler: failed process order: %v", err)
			}
		default:
			log.Printf("order.changed handler: ignoring message with status %s", msg.Status)
		}

		sess.MarkMessage(dtoMsg, "")
	}

	return nil
}
