package model

import "time"

type Reminder struct {
	ID       int        `json:"id"`
	UserID   int        `json:"user_id"`
	Text     string     `json:"text"`
	RemindAt *time.Time `json:"remind_at"`
	Done     bool       `json:"done"`
}
