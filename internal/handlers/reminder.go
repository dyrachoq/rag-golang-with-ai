package handlers

import (
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/dyrachoq/rag-golang-with-ai/internal/model"
	"github.com/gin-gonic/gin"
)

func timePtr(t time.Time) *time.Time {
	return &t
}

var reminders = []model.Reminder{
	{
		ID:       1,
		UserID:   1,
		Text:     "Купить молоко и хлеб",
		RemindAt: timePtr(time.Date(2026, 11, 27, 18, 0, 0, 0, time.UTC)),
		Done:     false,
	},
	{
		ID:       2,
		UserID:   1,
		Text:     "Сдать отчёт по проекту",
		RemindAt: timePtr(time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)),
		Done:     true,
	},
	{
		ID:       3,
		UserID:   1,
		Text:     "Позвонить родителям (без точного времени)",
		RemindAt: nil,
		Done:     false,
	},
	{
		ID:       4,
		UserID:   2,
		Text:     "Записаться к стоматологу",
		RemindAt: timePtr(time.Date(2026, 12, 1, 10, 30, 0, 0, time.UTC)),
		Done:     false,
	},
}

// Handlers
func GetReminders(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, reminders)
}

func GetreminerByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "invalid id"})
		return
	}

	for _, a := range reminders {
		if a.ID == id {
			c.IndentedJSON(http.StatusOK, a)
			return
		}
	}
	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "reminder not found"})
}

func PostReminder(c *gin.Context) {
	var newReminder model.Reminder
	if err := c.BindJSON(&newReminder); err != nil {
		return
	}

	reminders = append(reminders, newReminder)
	c.IndentedJSON(http.StatusOK, newReminder)
}

func DeleteReminer(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)

	if err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "invalid id"})
		return
	}
	for i, a := range reminders {
		if a.ID == id {
			reminders = slices.Delete(reminders, i, i+1)
			c.IndentedJSON(http.StatusOK, gin.H{"message": "reminder deleted"})
			return
		}
	}
	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "reminder not found"})
}
