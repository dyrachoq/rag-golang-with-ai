package model

import (
	"time"

	"github.com/pgvector/pgvector-go"
)

type Note struct {
	ID        int             `json:"id"`
	UserID    int             `json:"user_id"`
	Text      string          `json:"text"`
	Embedding pgvector.Vector `json:"embedding"`
	CreatedAt time.Time       `json:"created_at"`
}
