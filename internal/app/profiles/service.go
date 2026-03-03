package profiles

import (
	"sync"

	"dobby/internal/app/users"

	"github.com/google/uuid"
)

type Service interface {
	// Client-facing
	CreateClientProfile(userID uuid.UUID, input CreateClientProfileRequest) (*ProfileResponse, error)
	GetClientProfile(userID uuid.UUID) (*ProfileResponse, error)

	// Discovery
	ListNearbyDobbies(input NearbyDobbiesRequest) ([]ProfileSummary, error)
	GetDobbyProfile(id uuid.UUID) (*ProfileResponse, error)

	// Dobby-facing
	CreateDobbyProfile(userID uuid.UUID, input CreateDobbyProfileRequest) (*ProfileResponse, error)
	UpdateDobbyAvailability(userID uuid.UUID, status AvailabilityStatus) (*ProfileResponse, error)
}

type service struct {
	mu            sync.RWMutex
	users         users.Service
	clientByUser  map[uuid.UUID]*ProfileResponse
	dobbyByUser   map[uuid.UUID]*ProfileResponse
}

func NewService(userSvc users.Service) Service {
	return &service{
		users:        userSvc,
		clientByUser: make(map[uuid.UUID]*ProfileResponse),
		dobbyByUser:  make(map[uuid.UUID]*ProfileResponse),
	}
}

func (s *service) CreateClientProfile(userID uuid.UUID, input CreateClientProfileRequest) (*ProfileResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	res := &ProfileResponse{
		ID:     uuid.New(),
		UserID: userID,
		Name:   input.Name,
		Role:   RoleClient,
		Area:   input.Area,
	}
	s.clientByUser[userID] = res
	return res, nil
}

func (s *service) GetClientProfile(userID uuid.UUID) (*ProfileResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if p, ok := s.clientByUser[userID]; ok {
		return p, nil
	}
	return nil, nil
}

func (s *service) ListNearbyDobbies(input NearbyDobbiesRequest) ([]ProfileSummary, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []ProfileSummary
	for _, p := range s.dobbyByUser {
		if input.Area == "" || p.Area == input.Area {
			out = append(out, ProfileSummary{
				ID:             p.ID,
				UserID:         p.UserID,
				Name:           p.Name,
				PhotoURL:       p.PhotoURL,
				Area:           p.Area,
				ServicesOffered: p.ServicesOffered,
				PriceRange:     p.PriceRange,
				AvgRating:      p.AvgRating,
				RatingCount:    p.RatingCount,
				DistanceKm:     0,
			})
		}
	}
	return out, nil
}

func (s *service) GetDobbyProfile(id uuid.UUID) (*ProfileResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, p := range s.dobbyByUser {
		if p.ID == id || p.UserID == id {
			return p, nil
		}
	}
	return nil, nil
}

func (s *service) CreateDobbyProfile(userID uuid.UUID, input CreateDobbyProfileRequest) (*ProfileResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	res := &ProfileResponse{
		ID:             uuid.New(),
		UserID:         userID,
		Name:           input.Name,
		Nickname:       input.Nickname,
		PhotoURL:       input.PhotoURL,
		Role:           RoleDobby,
		Area:           input.Area,
		ServicesOffered: input.ServicesOffered,
		PriceRange:     input.PriceRange,
		WorkingDays:    input.WorkingDays,
		Availability:   AvailabilityAvailable,
	}
	s.dobbyByUser[userID] = res
	return res, nil
}

func (s *service) UpdateDobbyAvailability(userID uuid.UUID, status AvailabilityStatus) (*ProfileResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if p, ok := s.dobbyByUser[userID]; ok {
		p.Availability = status
		return p, nil
	}
	return nil, nil
}

