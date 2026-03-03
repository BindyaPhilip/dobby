package jobs

import (
	"sync"

	"github.com/google/uuid"
)

type Status string

const (
	StatusRequested  Status = "requested"
	StatusAccepted   Status = "accepted"
	StatusPickedUp   Status = "picked_up"
	StatusInProgress Status = "in_progress"
	StatusReady      Status = "ready"
	StatusDelivered  Status = "delivered"
)

type Service interface {
	CreateJob(input CreateJobRequest) (*JobResponse, error)
	UpdateStatus(id uuid.UUID, status Status) (*JobResponse, error)
	ListClientJobs(clientID uuid.UUID) ([]JobResponse, error)
	ListDobbyJobs(dobbyID uuid.UUID) ([]JobResponse, error)
}

type service struct {
	mu   sync.RWMutex
	jobs map[uuid.UUID]*JobResponse
}

func NewService() Service {
	return &service{
		jobs: make(map[uuid.UUID]*JobResponse),
	}
}

func (s *service) CreateJob(input CreateJobRequest) (*JobResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := uuid.New()
	job := &JobResponse{
		ID:           id,
		ClientID:     input.ClientID,
		DobbyID:      input.DobbyID,
		Status:       StatusRequested,
		Service:      input.Service,
		ClothesQty:   input.ClothesQty,
		PickupType:   input.PickupType,
		PreferredTime: input.PreferredTime,
	}
	s.jobs[id] = job
	return job, nil
}

func (s *service) UpdateStatus(id uuid.UUID, status Status) (*JobResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if job, ok := s.jobs[id]; ok {
		job.Status = status
		return job, nil
	}
	return nil, nil
}

func (s *service) ListClientJobs(clientID uuid.UUID) ([]JobResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []JobResponse
	for _, j := range s.jobs {
		if j.ClientID == clientID {
			out = append(out, *j)
		}
	}
	return out, nil
}

func (s *service) ListDobbyJobs(dobbyID uuid.UUID) ([]JobResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []JobResponse
	for _, j := range s.jobs {
		if j.DobbyID == dobbyID {
			out = append(out, *j)
		}
	}
	return out, nil
}

