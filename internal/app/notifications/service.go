package notifications

import (
	"sync"

	"github.com/google/uuid"
)

type Type string

const (
	TypeJobRequested    Type = "job_requested"
	TypeJobAccepted     Type = "job_accepted"
	TypeJobStatusChanged Type = "job_status_changed"
	TypeMessageReceived Type = "message_received"
)

type Notification struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"userId"`
	Type   Type      `json:"type"`
	Data   string    `json:"data"`
}

type Service interface {
	List(userID uuid.UUID) ([]Notification, error)
}

type service struct {
	mu   sync.RWMutex
	data map[uuid.UUID][]Notification
}

func NewService() Service {
	return &service{
		data: make(map[uuid.UUID][]Notification),
	}
}

func (s *service) List(userID uuid.UUID) ([]Notification, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.data[userID], nil
}

