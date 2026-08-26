package main

import (
	"net/http"

	"tractionpower/internal/config"
)

type Server struct {
	app    *app
	server *http.Server
}

func NewServer(a *app, cfg config.Config) *Server {
	mux := http.NewServeMux()
	s := &Server{app: a}
	mux.HandleFunc("/healthz", s.handleHealth)
	mux.HandleFunc("/", s.handleIndex)
	mux.HandleFunc("/api/v1/summary", s.handleSummary)
	mux.HandleFunc("/api/v1/unit/", s.handleUnit)
	mux.HandleFunc("/api/v1/protect/", s.handleProtect)
	mux.HandleFunc("/api/v1/telemetry", s.handleTelemetry)
	mux.HandleFunc("/api/v1/records", s.handleRecords)
	mux.HandleFunc("/api/v1/records/rotate", s.handleRotateRecords)
	mux.HandleFunc("/api/v1/alerts", s.handleAlerts)
	mux.HandleFunc("/api/v1/events", s.handleEvents)
	mux.HandleFunc("/api/v1/probe", s.handleProbe)
	return &Server{
		app:    a,
		server: &http.Server{Addr: cfg.Addr, Handler: mux},
	}
}

func (s *Server) ListenAndServe() error {
	return s.server.ListenAndServe()
}
