package chat

import "github.com/google/uuid"

type SendMessageRequest struct {
	JobID   uuid.UUID `json:"jobId"`
	FromID  uuid.UUID `json:"fromId"`
	ToID    uuid.UUID `json:"toId"`
	Content string    `json:"content"`
}

