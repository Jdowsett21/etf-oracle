package routes

import (
	"fmt"
	"net/http"
	"time"
)

func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/health", healthHandler)
	mux.HandleFunc("/", rootHandler)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

func rootHandler(w http.ResponseWriter, r *http.Request) {
	now := time.Now().Format(time.RFC3339)
	msg := fmt.Sprintf("ETF Oracle backend running %s\n", now)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(msg))
}