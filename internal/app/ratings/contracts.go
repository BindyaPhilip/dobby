package ratings

import "github.com/google/uuid"

type RateDobbyRequest struct {
	JobID   uuid.UUID `json:"jobId"`
	DobbyID uuid.UUID `json:"dobbyId"`
	ClientID uuid.UUID `json:"clientId"`
	Score   int       `json:"score"`
	Comment string    `json:"comment"`
}

type RatingResponse struct {
	ID       uuid.UUID `json:"id"`
	JobID    uuid.UUID `json:"jobId,omitempty"`
	DobbyID  uuid.UUID `json:"dobbyId"`
	ClientID uuid.UUID `json:"clientId,omitempty"`
	Score    int       `json:"score"`
	Comment  string    `json:"comment,omitempty"`
}

