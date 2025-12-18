package consumers

import (
	"log"

	"github.com/IBM/sarama"
)

func ConsumeUserRegistered(brokers []string) {
	consumer, err := sarama.NewConsumer(brokers, nil)
	if err != nil {
		log.Fatal(err)
	}

	part, err := consumer.ConsumePartition("user-registered", 0, sarama.OffsetNewest)
	if err != nil {
		log.Fatal(err)
	}

	for msg := range part.Messages() {
		log.Println("Received:", string(msg.Value))
	}
}
