package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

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
	orderspb "service-courier/proto/orders"
)

const address = "localhost:50051"

func main() {
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect to gRPC server: %v", err)
	}
	defer conn.Close()
	client := orderspb.NewOrdersServiceClient(conn)
	orderGateway := orders.NewGateway(client)
	
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	config := sarama.NewConfig()
	config.Version = sarama.V2_1_0_0
	config.Consumer.Offsets.Initial = sarama.OffsetOldest
	config.Consumer.Offsets.AutoCommit.Enable = true
	config.Consumer.Offsets.AutoCommit.Interval = 1 * time.Second
	broker := "localhost:9093"
	groupID := "order-worker"
	topic := "order.status.changed"

	kafkaClient, err := sarama.NewConsumerGroup([]string{broker}, groupID, config)
	if err != nil {
		log.Fatalf("unable to create kafka consumer group: %v", err)
	}
	// topic := "order.status.changed"
	// kafkaClient := kfk.CreateKafkaClient();
	defer kafkaClient.Close()

	cfg := cfg.LoadConfig()
	
	dbPool, err := db.NewDBPool(cfg)
	if err != nil {
		log.Fatal(err)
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

			select {
			case <-ctx.Done():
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

	var signal string
	select {
	case sig := <-sigChan:
		signal = sig.String()
	}

	cancel()

	log.Printf("Shutdown signal (%s)", signal)
}