package users

import (
	"sync"

	"github.com/google/uuid"
)

type Role string

const (
	RoleClient Role = "client"
	RoleDobby  Role = "dobby"
)

type Status string

const (
	StatusActive  Status = "active"
	StatusBlocked Status = "blocked"
)

type User struct {
	ID     uuid.UUID `json:"id"`
	Phone  string    `json:"phone"`
	Role   Role      `json:"role"`
	Status Status    `json:"status"`
}

type Service interface {
	FindOrCreateUserByPhone(phone string, role Role) (*User, error)
	GetUser(id uuid.UUID) (*User, error)
	GetOrCreateUser(id uuid.UUID, phone string, role Role) (*User, error)
}

type service struct {
	mu    sync.RWMutex
	users map[uuid.UUID]*User
}

func NewService() Service {
	return &service{
		users: make(map[uuid.UUID]*User),
	}
}

func (s *service) FindOrCreateUserByPhone(phone string, role Role) (*User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, u := range s.users {
		if u.Phone == phone {
			return u, nil
		}
	}

	u := &User{
		ID:     uuid.New(),
		Phone:  phone,
		Role:   role,
		Status: StatusActive,
	}
	s.users[u.ID] = u
	return u, nil
}

func (s *service) GetUser(id uuid.UUID) (*User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if u, ok := s.users[id]; ok {
		return u, nil
	}
	return nil, nil
}

func (s *service) GetOrCreateUser(id uuid.UUID, phone string, role Role) (*User, error) {
	if id != uuid.Nil {
		if u, _ := s.GetUser(id); u != nil {
			return u, nil
		}
	}
	return s.FindOrCreateUserByPhone(phone, role)
}

