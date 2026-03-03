package auth

import (
	"sync"
	"time"

	"dobby/internal/app/users"
)

type Purpose string

const (
	PurposeSignup Purpose = "signup"
	PurposeLogin  Purpose = "login"
)

type Verification struct {
	Phone    string
	Code     string
	Purpose  Purpose
	Expires  time.Time
	Consumed bool
}

type Service interface {
	RequestCode(phone string, purpose Purpose) error
	VerifyCode(phone, code string, role users.Role) (*users.User, string, error)
}

type service struct {
	mu      sync.Mutex
	store   map[string]*Verification
	userSvc users.Service
}

func NewService(userSvc users.Service) Service {
	return &service{
		store:   make(map[string]*Verification),
		userSvc: userSvc,
	}
}

func (s *service) RequestCode(phone string, purpose Purpose) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.store[phone] = &Verification{
		Phone:   phone,
		Code:    "123456", // static for MVP
		Purpose: purpose,
		Expires: time.Now().Add(5 * time.Minute),
	}
	return nil
}

func (s *service) VerifyCode(phone, code string, role users.Role) (*users.User, string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	v, ok := s.store[phone]
	if !ok || v.Consumed || time.Now().After(v.Expires) || v.Code != code {
		return nil, "", ErrInvalidCode
	}
	v.Consumed = true

	u, err := s.userSvc.FindOrCreateUserByPhone(phone, role)
	if err != nil {
		return nil, "", err
	}

	token := u.ID.String()
	return u, token, nil
}

