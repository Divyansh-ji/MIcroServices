package consumers

import (
	"encoding/json"
	"log"
	"notifcation-services/internal/models"
	"notifcation-services/internal/services"
	"os"

	"github.com/IBM/sarama"
)

func ConsumeUserRegistered() {
	broker := os.Getenv("KAFKA_BROKER")

	consumer, err := sarama.NewConsumer([]string{broker}, nil)
	if err != nil {
		log.Fatal("Error creating consumer:", err)
	}
	defer consumer.Close()

	partitions, err := consumer.Partitions("user-registered")
	if err != nil {
		log.Fatal("Error getting partitions:", err)
	}

	log.Println("🚀 Notification Service Started. Waiting for events...")

	for _, partition := range partitions {
		pc, err := consumer.ConsumePartition("user-registered", partition, sarama.OffsetNewest)
		if err != nil {
			log.Fatal("Error consuming partition:", err)
		}

		go func(pc sarama.PartitionConsumer) {
			defer pc.Close()

			for msg := range pc.Messages() {
				log.Println("📥 Received Event:", string(msg.Value))

				var event models.User

				if err := json.Unmarshal(msg.Value, &event); err != nil {
					log.Println("❌ Error decoding event JSON:", err)
					continue
				}

				// call notification service
				services.EmailServices(event.Name, event.Email)
			}
		}(pc)

	}

	select {} // block forever
}
