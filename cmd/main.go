package main

import (
	"log"
	"os"

	s "github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	log := log.New(os.Stdout, "APP: ", log.LstdFlags)

	server := s.NewWithWrapper(log)

	log.Println("Starting server...")

	if err := server.Server.ListenAndServe(); err != nil {
		log.Fatal("Server failed: ", err)
	}
}
