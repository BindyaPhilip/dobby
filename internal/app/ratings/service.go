package ratings

import "github.com/google/uuid"

type Service interface {
	RateDobby(input RateDobbyRequest) (*RatingResponse, error)
	ListDobbyRatings(dobbyID uuid.UUID) ([]RatingResponse, error)
}

type service struct{}

func NewService() Service {
	return &service{}
}

func (s *service) RateDobby(input RateDobbyRequest) (*RatingResponse, error) {
	return &RatingResponse{
		ID:      uuid.New(),
		DobbyID: input.DobbyID,
		Score:   input.Score,
		Comment: input.Comment,
	}, nil
}

func (s *service) ListDobbyRatings(dobbyID uuid.UUID) ([]RatingResponse, error) {
	return []RatingResponse{}, nil
}

