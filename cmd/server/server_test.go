package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"tractionpower/internal/config"
)

func TestHealthAndSummary(t *testing.T) {
	cfg := config.Default()
	cfg.DataDir = t.TempDir()
	cfg.TripTimeout = 200 * time.Millisecond
	a, err := buildApp(cfg)
	if err != nil {
		t.Fatalf("build app: %v", err)
	}
	srv := NewServer(a, cfg)
	ts := httptest.NewServer(srv.server.Handler)
	defer ts.Close()
	resp, err := http.Get(ts.URL + "/healthz")
	if err != nil {
		t.Fatalf("healthz: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("healthz status = %d", resp.StatusCode)
	}
	resp, err = http.Get(ts.URL + "/api/v1/summary")
	if err != nil {
		t.Fatalf("summary: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("summary status = %d", resp.StatusCode)
	}
}

func TestTelemetryAndProbe(t *testing.T) {
	cfg := config.Default()
	cfg.DataDir = t.TempDir()
	cfg.TripTimeout = 200 * time.Millisecond
	a, err := buildApp(cfg)
	if err != nil {
		t.Fatalf("build app: %v", err)
	}
	srv := NewServer(a, cfg)
	ts := httptest.NewServer(srv.server.Handler)
	defer ts.Close()
	body, _ := json.Marshal(map[string]interface{}{"unit_id": "U01", "voltage": 1500})
	resp, err := http.Post(ts.URL+"/api/v1/telemetry", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("telemetry: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("telemetry status = %d", resp.StatusCode)
	}
	resp, err = http.Get(ts.URL + "/api/v1/probe")
	if err != nil {
		t.Fatalf("probe: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("probe status = %d", resp.StatusCode)
	}
}
