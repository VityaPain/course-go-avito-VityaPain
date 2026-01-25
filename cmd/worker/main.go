package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/IBM/sarama"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"service-courier/internal/gateway/orders"
	orderChangedHandler "service-courier/internal/handlers/queues/order/changed"
	courierRepository "service-courier/internal/repository/courier"
	deliveryRepository "service-courier/internal/repository/delivery"
	"service-courier/internal/repository/utils/transaction"
	"service-courier/internal/usecase/delivery"
	orderChangedUC "service-courier/internal/usecase/order/changed"
	cfg "service-courier/pkg/config"
	"service-courier/pkg/db"
	kfk "service-courier/pkg/kafka"
	orderspb "service-courier/proto/orders"
)

const address = "localhost:50051"

func main() {
	// address := os.Getenv("GRPC_ADRESS");
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect to gRPC server: %v", err)
	}
	defer func() {
		if err := conn.Close(); err != nil {
			log.Printf("Failed to close gRPC connection: %v", err)
		}
	}()
	client := orderspb.NewOrdersServiceClient(conn)
	orderGateway := orders.NewGateway(client)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	topic := os.Getenv("KAFKA_TOPIC")
	kafkaClient := kfk.CreateKafkaClient()
	defer func() {
		if err := kafkaClient.Close(); err != nil {
			log.Printf("Failed to close Kafka client: %v", err)
		}
	}()

	cfg := cfg.LoadConfig()

	dbPool, err := db.NewDBPool(cfg)
	if err != nil {
		log.Printf("failed to init db pool: %v", err)
		return
	}
	transactionManager := transaction.NewManager(dbPool)

	courierRepository := courierRepository.NewCourierRepository(transactionManager)
	deliveryRepository := deliveryRepository.NewDeliveryRepository(transactionManager)
	deliveryUseCase := delivery.NewDeliveryUseCase(deliveryRepository, courierRepository, transactionManager)

	orderChangedUC := orderChangedUC.NewUsecase(deliveryUseCase, orderGateway)
	orderChangeHandler := orderChangedHandler.NewHandler(orderChangedUC)

	go func() {
		for {
			err := kafkaClient.Consume(ctx, []string{topic}, orderChangeHandler)
			if err != nil {
				log.Printf("consume error: %v", err)
			}
			if err := kafkaClient.Consume(ctx, []string{topic}, orderChangeHandler); err != nil {
				if errors.Is(err, sarama.ErrClosedConsumerGroup) {
					return
				}
				log.Panicf("Error from consumer: %v", err)
			}

			if ctx.Err() != nil {
				return
			}
		}
	}()

	log.Println("Assign worker started")

	waitGracefulShutdown(cancel)

	log.Println("Assign worker stopped gracefully.")
}

func waitGracefulShutdown(cancel context.CancelFunc) {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	sig := <-sigChan
	cancel()

	log.Printf("Shutdown signal (%s)", sig.String())
}
