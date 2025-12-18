package handlers

import (
	"net/http"
	"user-services/internal/models"
	"user-services/internal/producers"
	"user-services/internal/services"

	"github.com/IBM/sarama"
	"github.com/gin-gonic/gin"
)

func RegisterUserHandler(producer sarama.SyncProducer) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.User

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"message": "internal server error",
			})
			return
		}

		_, err := services.RegisterUser(req.Name, req.Email, req.Password)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		//publising the user-register evetn to Kafka
		producers.PublishUserRegistered(producer, req.ID, req.Name, req.Email)
	}
}
