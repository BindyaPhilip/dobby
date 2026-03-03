package chat

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/google/uuid"
)

func InitializeRoutes(router *mux.Router, svc Service) http.Handler {
	group := router.PathPrefix("/api").Subrouter()

	group.HandleFunc("/jobs/{id}/messages", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			var req SendMessageRequest
			jobIDStr := mux.Vars(r)["id"]
			jobID, err := uuid.Parse(jobIDStr)
			if err != nil {
				http.Error(w, "invalid job id", http.StatusBadRequest)
				return
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			req.JobID = jobID
			res, err := svc.SendMessage(req)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			writeJSON(w, http.StatusCreated, res)
		case http.MethodGet:
			jobIDStr := mux.Vars(r)["id"]
			jobID, err := uuid.Parse(jobIDStr)
			if err != nil {
				http.Error(w, "invalid job id", http.StatusBadRequest)
				return
			}
			res, err := svc.ListMessages(jobID)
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

