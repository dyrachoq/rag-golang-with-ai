package handlers

import (
	"net/http"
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

func PostReminder(c *gin.Context) {
	var newReminder model.Reminder
	if err := c.BindJSON(&newReminder); err != nil {
		return
	}

	reminders = append(reminders, newReminder)
	c.IndentedJSON(http.StatusOK, newReminder)
}
