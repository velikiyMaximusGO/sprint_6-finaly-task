package server

import (
	"log"
	"net/http"
	"time"

	h "github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

type AppServer struct {
	Log    *log.Logger
	Server *http.Server
}

func New(log *log.Logger) *http.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/", h.MainHandler)
	mux.HandleFunc("/upload", h.UploadHandler)

	server := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ErrorLog:     log,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	return server
}

func NewWithWrapper(log *log.Logger) *AppServer {
	return &AppServer{
		Log:    log,
		Server: New(log),
	}
}
