package db

import (
	"fmt"
	"log"
	"notifcation-services/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	dsn := "host=localhost user=myuser password=mypassword dbname=notificationdb port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect to database:", err)
	}

	DB = db
	fmt.Println("🟢 Database connected successfully")

	// migrate models
	if err := DB.AutoMigrate(&models.Notification{}); err != nil {
		log.Fatal("❌ Migration failed:", err)
	}
	fmt.Println("📦 Models migrated")

}
