package main

import (
	"log"
	"os"

	"user-services/internal/db"
	"user-services/internal/handlers"
	"user-services/internal/producers"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func init() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}
}

func main() {
	// connect database
	db.Connect()

	// create kafka sync producer
	brokers := []string{os.Getenv("KAFKA_BROKER")}
	producer := producers.NewKafkaProducer(brokers)

	r := gin.Default()

	// Register API
	r.POST("/api/users/register", handlers.RegisterUserHandler(producer))

	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
