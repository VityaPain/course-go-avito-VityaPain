package kafka

import (
	"log"
	"os"
	"time"

	"github.com/IBM/sarama"
)

func CreateKafkaClient() sarama.ConsumerGroup {
	config := sarama.NewConfig()
	config.Version = sarama.V2_1_0_0
	config.Consumer.Offsets.Initial = sarama.OffsetOldest
	config.Consumer.Offsets.AutoCommit.Enable = true
	config.Consumer.Offsets.AutoCommit.Interval = 1 * time.Second
	broker := os.Getenv("KAFKA_BROKER")
	groupID := os.Getenv("KAFKA_CONSUMER_GROUP_ID")

	kafkaClient, err := sarama.NewConsumerGroup([]string{broker}, groupID, config)
	if err != nil {
		log.Fatalf("unable to create kafka consumer group: %v", err)
	}

	return kafkaClient
}
