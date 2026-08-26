package unit

import (
	"context"
	"testing"

	"tractionpower/internal/dc"
	"tractionpower/internal/event"
	"tractionpower/internal/load"
	"tractionpower/internal/record"
)

func TestUnitStartStopHappyPath(t *testing.T) {
	bus := event.NewBus()
	u := NewUnit("U01", 250, bus)
	mon := dc.NewMonitor("U01-DC", dc.Thresholds{Over: 1800, Under: 900}, bus)
	mon.Sample(1000)
	loadSvc := load.New(bus)
	rec := record.NewRecorder(t.TempDir(), bus)
	t.Cleanup(func() { _ = rec.Close() })
	ctx := context.Background()
	if err := u.Start(ctx, mon, loadSvc, rec); err != nil {
		t.Fatalf("start: %v", err)
	}
	if u.State() != UnitRunning {
		t.Fatalf("state = %v, want running", u.State())
	}
	if loadSvc.Total() != 250 {
		t.Fatalf("total load = %v, want 250", loadSvc.Total())
	}
	if rec.Entries() != 1 {
		t.Fatalf("records = %d, want 1", rec.Entries())
	}
	if u.StartedAt().IsZero() {
		t.Fatal("started at is zero")
	}
	if err := u.Stop(ctx, loadSvc, rec); err != nil {
		t.Fatalf("stop: %v", err)
	}
	if u.State() != UnitOff {
		t.Fatalf("state = %v, want off", u.State())
	}
	if loadSvc.Total() != 0 {
		t.Fatalf("total load after stop = %v", loadSvc.Total())
	}
	if u.RunningFor() != 0 {
		t.Fatalf("running for should be zero after stop")
	}
}

func TestUnitStateHelpers(t *testing.T) {
	bus := event.NewBus()
	u := NewUnit("U02", 500, bus)
	if u.State() != UnitOff {
		t.Fatalf("initial state = %v", u.State())
	}
	if err := u.SetLocal(true); err != nil {
		t.Fatalf("set local: %v", err)
	}
	if !u.LocalMode() {
		t.Fatal("local mode not set")
	}
	if err := u.SetLocal(false); err != nil {
		t.Fatalf("set local off: %v", err)
	}
	if u.LastError() != "" {
		t.Fatalf("last error should be empty, got %q", u.LastError())
	}
}

func TestUnitApplyEventOrdering(t *testing.T) {
	bus := event.NewBus()
	u := NewUnit("U04", 250, bus)
	u.ApplyEvent(event.Event{Kind: event.KindUnitState, UnitID: "U04", Seq: 1, Payload: map[string]string{"state": "running"}})
	u.ApplyEvent(event.Event{Kind: event.KindUnitState, UnitID: "U04", Seq: 2, Payload: map[string]string{"state": "stopping"}})
	u.ApplyEvent(event.Event{Kind: event.KindUnitState, UnitID: "U04", Seq: 3, Payload: map[string]string{"state": "off"}})
	if u.State() != UnitOff {
		t.Fatalf("state = %v, want off", u.State())
	}
	if u.LastEventSeq() != 3 {
		t.Fatalf("last seq = %d, want 3", u.LastEventSeq())
	}
}

func TestUnitStartBusyWhenRunning(t *testing.T) {
	bus := event.NewBus()
	u := NewUnit("U05", 250, bus)
	mon := dc.NewMonitor("U05-DC", dc.Thresholds{Over: 1800, Under: 900}, bus)
	mon.Sample(1000)
	loadSvc := load.New(bus)
	rec := record.NewRecorder(t.TempDir(), bus)
	t.Cleanup(func() { _ = rec.Close() })
	if err := u.Start(context.Background(), mon, loadSvc, rec); err != nil {
		t.Fatalf("start: %v", err)
	}
	if err := u.Start(context.Background(), mon, loadSvc, rec); err == nil {
		t.Fatal("second start while running should fail")
	}
}
