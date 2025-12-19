package worker

import (
	"log"
	"notifcation-services/internal/consumers"
	"notifcation-services/internal/db"
)

func main() {
	db.Connect()

	log.Println("Starting the Notification Worker")
	consumers.ConsumeUserRegistered()
}
