package auth

import (
	"encoding/json"
	"net/http"

	"dobby/internal/app/users"

	"github.com/gorilla/mux"
)

type requestCodePayload struct {
	Phone   string  `json:"phone"`
	Purpose Purpose `json:"purpose"`
}

type verifyCodePayload struct {
	Phone string      `json:"phone"`
	Code  string      `json:"code"`
	Role  users.Role  `json:"role"`
}

type verifyResponse struct {
	User  *users.User `json:"user"`
	Token string      `json:"token"`
}

func InitializeRoutes(router *mux.Router, svc Service, userSvc users.Service) http.Handler {
	group := router.PathPrefix("/auth/phone").Subrouter()

	group.HandleFunc("/request-code", func(w http.ResponseWriter, r *http.Request) {
		var body requestCodePayload
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if body.Phone == "" {
			http.Error(w, "phone is required", http.StatusBadRequest)
			return
		}
		if body.Purpose == "" {
			body.Purpose = PurposeSignup
		}
		if err := svc.RequestCode(body.Phone, body.Purpose); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}).Methods(http.MethodPost)

	group.HandleFunc("/verify", func(w http.ResponseWriter, r *http.Request) {
		var body verifyCodePayload
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if body.Phone == "" || body.Code == "" {
			http.Error(w, "phone and code are required", http.StatusBadRequest)
			return
		}
		if body.Role == "" {
			body.Role = users.RoleClient
		}
		u, token, err := svc.VerifyCode(body.Phone, body.Code, body.Role)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}
		writeJSON(w, http.StatusOK, verifyResponse{
			User:  u,
			Token: token,
		})
	}).Methods(http.MethodPost)

	return group
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

