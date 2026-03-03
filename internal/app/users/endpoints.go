package users

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/google/uuid"
)

// For MVP we assume auth is handled via headers:
// X-User-Id and X-User-Role. In a real system this would be JWT-based.

func InitializeRoutes(router *mux.Router, svc Service) http.Handler {
	group := router.PathPrefix("/me").Subrouter()

	group.HandleFunc("", func(w http.ResponseWriter, r *http.Request) {
		userIDStr := r.Header.Get("X-User-Id")
		if userIDStr == "" {
			http.Error(w, "missing X-User-Id header", http.StatusUnauthorized)
			return
		}
		id, err := uuid.Parse(userIDStr)
		if err != nil {
			http.Error(w, "invalid user id", http.StatusUnauthorized)
			return
		}
		user, err := svc.GetUser(id)
		if err != nil || user == nil {
			http.Error(w, "user not found", http.StatusUnauthorized)
			return
		}
		writeJSON(w, http.StatusOK, user)
	}).Methods(http.MethodGet)

	return group
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

