package handlers

import (
	"context"

	"dobby/config"
	"dobby/internal/app/auth"
	"dobby/internal/app/chat"
	"dobby/internal/app/jobs"
	"dobby/internal/app/notifications"
	"dobby/internal/app/profiles"
	"dobby/internal/app/ratings"
	"dobby/internal/app/trust"
	"dobby/internal/app/users"

	"github.com/gorilla/mux"
)

type Handler struct {
	UserService         users.Service
	AuthService         auth.Service
	ProfilesService     profiles.Service
	JobsService         jobs.Service
	ChatService         chat.Service
	RatingsService      ratings.Service
	NotificationService notifications.Service
	TrustService        trust.Service
}

func NewHandler(ctx context.Context, cfg *config.Config, router *mux.Router) {
	userSvc := users.NewService()

	h := &Handler{
		UserService:         userSvc,
		AuthService:         auth.NewService(userSvc),
		ProfilesService:     profiles.NewService(userSvc),
		JobsService:         jobs.NewService(),
		ChatService:         chat.NewService(),
		RatingsService:      ratings.NewService(),
		NotificationService: notifications.NewService(),
		TrustService:        trust.NewService(),
	}

	h.initRoutes(router)
}

func (h *Handler) initRoutes(router *mux.Router) {
	// Auth & current user
	auth.InitializeRoutes(router, h.AuthService, h.UserService)
	users.InitializeRoutes(router, h.UserService)

	// Profiles and discovery
	profiles.InitializeRoutes(router, h.ProfilesService)

	// Jobs, chat, ratings
	jobs.InitializeRoutes(router, h.JobsService)
	chat.InitializeRoutes(router, h.ChatService)
	ratings.InitializeRoutes(router, h.RatingsService)

	// Notifications and trust & safety
	notifications.InitializeRoutes(router, h.NotificationService)
	trust.InitializeRoutes(router, h.TrustService)
}

