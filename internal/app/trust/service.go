package trust

import (
	"sync"

	"github.com/google/uuid"
)

type Report struct {
	ID              uuid.UUID `json:"id"`
	ReporterUserID  uuid.UUID `json:"reporterUserId"`
	ReportedUserID  uuid.UUID `json:"reportedUserId"`
	JobID           uuid.UUID `json:"jobId,omitempty"`
	Reason          string    `json:"reason"`
	Details         string    `json:"details"`
}

type Block struct {
	ID            uuid.UUID `json:"id"`
	BlockerUserID uuid.UUID `json:"blockerUserId"`
	BlockedUserID uuid.UUID `json:"blockedUserId"`
}

type Service interface {
	CreateReport(r Report) (*Report, error)
	CreateBlock(b Block) (*Block, error)
	ListBlocks(userID uuid.UUID) ([]Block, error)
	DeleteBlock(userID, blockedUserID uuid.UUID) error
}

type service struct {
	mu      sync.RWMutex
	reports []Report
	blocks  []Block
}

func NewService() Service {
	return &service{
		reports: []Report{},
		blocks:  []Block{},
	}
}

func (s *service) CreateReport(r Report) (*Report, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r.ID = uuid.New()
	s.reports = append(s.reports, r)
	return &r, nil
}

func (s *service) CreateBlock(b Block) (*Block, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b.ID = uuid.New()
	s.blocks = append(s.blocks, b)
	return &b, nil
}

func (s *service) ListBlocks(userID uuid.UUID) ([]Block, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []Block
	for _, b := range s.blocks {
		if b.BlockerUserID == userID {
			out = append(out, b)
		}
	}
	return out, nil
}

func (s *service) DeleteBlock(userID, blockedUserID uuid.UUID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var filtered []Block
	for _, b := range s.blocks {
		if !(b.BlockerUserID == userID && b.BlockedUserID == blockedUserID) {
			filtered = append(filtered, b)
		}
	}
	s.blocks = filtered
	return nil
}

