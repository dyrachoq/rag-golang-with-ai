package main

import (
	"github.com/dyrachoq/rag-golang-with-ai/internal/handlers"
	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	router.GET("/reminders", handlers.GetReminders)
	router.GET("/reminders/:id", handlers.GetreminerByID)
	router.POST("/reminders", handlers.PostReminder)
	router.Run("localhost:8080")
}
