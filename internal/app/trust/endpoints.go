package trust

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/google/uuid"
)

func InitializeRoutes(router *mux.Router, svc Service) http.Handler {
	reports := router.PathPrefix("/reports").Subrouter()
	blocks := router.PathPrefix("/blocks").Subrouter()

	reports.HandleFunc("", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			ReportedUserID string `json:"reportedUserId"`
			JobID          string `json:"jobId"`
			Reason         string `json:"reason"`
			Details        string `json:"details"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		reporterStr := r.Header.Get("X-User-Id")
		reporterID, err := uuid.Parse(reporterStr)
		if err != nil {
			http.Error(w, "invalid reporter id", http.StatusUnauthorized)
			return
		}
		reportedID, err := uuid.Parse(body.ReportedUserID)
		if err != nil {
			http.Error(w, "invalid reported user id", http.StatusBadRequest)
			return
		}
		var jobID uuid.UUID
		if body.JobID != "" {
			jobID, _ = uuid.Parse(body.JobID)
		}
		res, err := svc.CreateReport(Report{
			ReporterUserID: reporterID,
			ReportedUserID: reportedID,
			JobID:          jobID,
			Reason:         body.Reason,
			Details:        body.Details,
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusCreated, res)
	}).Methods(http.MethodPost)

	blocks.HandleFunc("", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			BlockedUserID string `json:"blockedUserId"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		meStr := r.Header.Get("X-User-Id")
		meID, err := uuid.Parse(meStr)
		if err != nil {
			http.Error(w, "invalid user id", http.StatusUnauthorized)
			return
		}
		blockedID, err := uuid.Parse(body.BlockedUserID)
		if err != nil {
			http.Error(w, "invalid blocked user id", http.StatusBadRequest)
			return
		}
		res, err := svc.CreateBlock(Block{
			BlockerUserID: meID,
			BlockedUserID: blockedID,
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusCreated, res)
	}).Methods(http.MethodPost)

	blocks.HandleFunc("", func(w http.ResponseWriter, r *http.Request) {
		meStr := r.Header.Get("X-User-Id")
		meID, err := uuid.Parse(meStr)
		if err != nil {
			http.Error(w, "invalid user id", http.StatusUnauthorized)
			return
		}
		items, err := svc.ListBlocks(meID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, items)
	}).Methods(http.MethodGet)

	blocks.HandleFunc("/{blockedUserId}", func(w http.ResponseWriter, r *http.Request) {
		meStr := r.Header.Get("X-User-Id")
		meID, err := uuid.Parse(meStr)
		if err != nil {
			http.Error(w, "invalid user id", http.StatusUnauthorized)
			return
		}
		blockedStr := mux.Vars(r)["blockedUserId"]
		blockedID, err := uuid.Parse(blockedStr)
		if err != nil {
			http.Error(w, "invalid blocked user id", http.StatusBadRequest)
			return
		}
		if err := svc.DeleteBlock(meID, blockedID); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}).Methods(http.MethodDelete)

	return router
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

