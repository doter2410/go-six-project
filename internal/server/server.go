package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
	"github.com/go-chi/chi/v5"
)

type Server struct {
	Logger     *log.Logger
	HttpServer *http.Server
}

func Router(logI *log.Logger) *Server {
	r := chi.NewRouter()
	r.HandleFunc("/", handlers.HandlerIndex)
	r.Post("/upload", handlers.HandlerUpload)

	var server = &Server{
		Logger: logI,
		HttpServer: &http.Server{
			Addr:         ":8080",
			Handler:      r,
			ErrorLog:     logI,
			ReadTimeout:  5 * time.Second,
			WriteTimeout: 10 * time.Second,
			IdleTimeout:  15 * time.Second,
		},
	}
	return server
}
