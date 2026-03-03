package ratings

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/google/uuid"
)

func InitializeRoutes(router *mux.Router, svc Service) http.Handler {
	group := router.PathPrefix("/api").Subrouter()

	group.HandleFunc("/dobbies/{id}/ratings", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			var req RateDobbyRequest
			dobbyIDStr := mux.Vars(r)["id"]
			dobbyID, err := uuid.Parse(dobbyIDStr)
			if err != nil {
				http.Error(w, "invalid dobby id", http.StatusBadRequest)
				return
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			req.DobbyID = dobbyID
			res, err := svc.RateDobby(req)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			writeJSON(w, http.StatusCreated, res)
		case http.MethodGet:
			dobbyIDStr := mux.Vars(r)["id"]
			dobbyID, err := uuid.Parse(dobbyIDStr)
			if err != nil {
				http.Error(w, "invalid dobby id", http.StatusBadRequest)
				return
			}
			res, err := svc.ListDobbyRatings(dobbyID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			writeJSON(w, http.StatusOK, res)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}).Methods(http.MethodPost, http.MethodGet)

	return group
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

