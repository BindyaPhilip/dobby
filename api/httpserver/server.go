package httpserver

import (
	"context"
	"net/http"

	"dobby/api/httpserver/handlers"
	"dobby/config"

	"github.com/gorilla/mux"
)

func NewServer(ctx context.Context, cfg *config.Config) http.Handler {
	router := mux.NewRouter()
	router.Use(commonMiddleware)

	// Versioned API prefix
	api := router.PathPrefix("/api/v1").Subrouter()

	handlers.NewHandler(ctx, cfg, api)

	return router
}

func commonMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, PUT, POST, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length, Accept-Encoding, Authorization, X-Requested-With, X-Forwarded-For")
		if r.Method == http.MethodOptions {
			return
		}
		next.ServeHTTP(w, r)
	})
}

