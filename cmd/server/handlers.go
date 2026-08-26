package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"tractionpower/internal/event"
)

func writeJSON(w http.ResponseWriter, status int, value interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	http.ServeFile(w, r, "web/console.html")
}

func (s *Server) handleSummary(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.app.console.Summary())
}

func (s *Server) handleUnit(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 4 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad path"})
		return
	}
	id := parts[3]
	action := parts[4]
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	switch r.Method {
	case http.MethodPost:
		switch action {
		case "start":
			if err := s.app.startUnit(ctx, id); err != nil {
				writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
				return
			}
			writeJSON(w, http.StatusOK, map[string]string{"unit": id, "result": "started"})
		case "stop":
			if err := s.app.stopUnit(ctx, id); err != nil {
				writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
				return
			}
			writeJSON(w, http.StatusOK, map[string]string{"unit": id, "result": "stopped"})
		case "local":
			var body struct {
				Local bool `json:"local"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
				return
			}
			if err := s.app.setLocal(id, body.Local); err != nil {
				writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
				return
			}
			writeJSON(w, http.StatusOK, map[string]string{"unit": id, "local": fmt.Sprintf("%v", body.Local)})
		default:
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown action"})
		}
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
	}
}

func (s *Server) handleProtect(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 4 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad path"})
		return
	}
	id := parts[3]
	action := parts[4]
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	switch r.Method {
	case http.MethodPost:
		switch action {
		case "trip":
			var body struct {
				Reason string `json:"reason"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
				return
			}
			if err := s.app.trip(ctx, id, body.Reason); err != nil {
				writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
				return
			}
			writeJSON(w, http.StatusOK, map[string]string{"protect": id, "result": "tripped"})
		case "restore":
			var body struct {
				CommandID string `json:"command_id"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
				return
			}
			if body.CommandID == "" {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "command_id is required"})
				return
			}
			if err := s.app.restore(ctx, body.CommandID, id); err != nil {
				writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
				return
			}
			writeJSON(w, http.StatusOK, map[string]string{"protect": id, "result": "restored"})
		default:
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown action"})
		}
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
	}
}

func (s *Server) handleTelemetry(w http.ResponseWriter, r *http.Request) {
	var body struct {
		UnitID  string  `json:"unit_id"`
		Voltage float64 `json:"voltage"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	ms, ok := s.app.sampleUnit(body.UnitID, body.Voltage)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "unknown unit"})
		return
	}
	history := s.app.fleet.Get(body.UnitID + "-DC").History()
	if len(history) > 20 {
		history = history[len(history)-20:]
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"measurement": ms,
		"history":     history,
	})
}

func (s *Server) handleRecords(w http.ResponseWriter, r *http.Request) {
	latest := s.app.records.Latest()
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"entries":          s.app.records.Entries(),
		"active_handles":   s.app.records.Active(),
		"last_fingerprint": s.app.records.LastFingerprint(),
		"latest":           latest,
	})
}

func (s *Server) handleAlerts(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"count":  s.app.alarms.Count(),
		"alerts": s.app.alarms.Alerts(),
		"latest": s.app.alarms.Latest(),
	})
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	limit := 64
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			limit = parsed
		}
	}
	kind := r.URL.Query().Get("kind")
	rows := s.app.bus.Recent(event.KindUnitState, limit)
	if kind != "" {
		from := int64(0)
		if raw := r.URL.Query().Get("from"); raw != "" {
			if parsed, err := strconv.ParseInt(raw, 10, 64); err == nil {
				from = parsed
			}
		}
		rows = s.app.bus.History(event.Kind(kind), from)
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"events":     rows,
		"capacity":   s.app.bus.Capacity(),
		"latest_seq": s.app.bus.LatestSeq(),
	})
}

func (s *Server) handleRotateRecords(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if err := s.app.records.Rotate(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"result": "rotated"})
}

func (s *Server) handleProbe(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.app.runProbe())
}
