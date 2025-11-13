package main

import (
	"log"

	"github.com/joho/godotenv"
)

func initEnv() error {
	if err := godotenv.Load(); err != nil {
		log.Println("initEnv: .env not loaded:", err)
		return err
	}
	return nil
}