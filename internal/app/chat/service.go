package chat

import "github.com/google/uuid"

type Message struct {
	ID        uuid.UUID `json:"id"`
	JobID     uuid.UUID `json:"jobId"`
	FromID    uuid.UUID `json:"fromId"`
	ToID      uuid.UUID `json:"toId"`
	Content   string    `json:"content"`
	CreatedAt string    `json:"createdAt"`
}

type Service interface {
	SendMessage(input SendMessageRequest) (*Message, error)
	ListMessages(jobID uuid.UUID) ([]Message, error)
}

type service struct{}

func NewService() Service {
	return &service{}
}

func (s *service) SendMessage(input SendMessageRequest) (*Message, error) {
	return &Message{
		ID:      uuid.New(),
		JobID:   input.JobID,
		FromID:  input.FromID,
		ToID:    input.ToID,
		Content: input.Content,
	}, nil
}

func (s *service) ListMessages(jobID uuid.UUID) ([]Message, error) {
	return []Message{}, nil
}

