package main

import (
	"fmt"
	"log"
	"etf-oracle/db"
	"net/http"
)

func main() {
	// load envs
	if err := initEnv(); err != nil {
		log.Println("No .env file found")
	}

	// start db
	if err := db.Connect(); err != nil {
		panic(fmt.Sprintf("failed to connect to db: %v\n", err))
	}

	// start server
	server := newServer()
	fmt.Printf("Listening on port %s\n", server.Addr)
	
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		fmt.Printf("server error: %v", err)
	}
}
