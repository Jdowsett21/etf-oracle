package main

import (
	"net/http"
	"time"

	"etf-oracle/routes"
)

func newServer() *http.Server{
	mux := http.NewServeMux()
	routes.RegisterRoutes(mux)

	return &http.Server{
		Addr: ":9000",
		Handler: mux,
		ReadTimeout: 5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}
}