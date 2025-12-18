package producers

import (
	"fmt"
	"log"

	"github.com/IBM/sarama"
)

func NewKafkaProducer(broker []string) sarama.SyncProducer {
	config := sarama.NewConfig()
	config.Producer.Return.Successes = true

	producer, err := sarama.NewSyncProducer(broker, config)
	if err != nil {
		panic(err)
	}
	return producer
}
func PublishUserRegistered(producer sarama.SyncProducer, userID int, name, email string) {
	msg := fmt.Sprintf(`{"user_id": %d, "name": "%s", "email": "%s"}`, userID, name, email)

	_, _, err := producer.SendMessage(&sarama.ProducerMessage{
		Topic: "user-registered",
		Value: sarama.StringEncoder(msg),
	})

	if err != nil {
		log.Println("Failed to send message: ", err)
	} else {
		log.Println("Event sent to Kafka topic user-registered")
	}
}
