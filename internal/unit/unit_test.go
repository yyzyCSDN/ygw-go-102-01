package unit

import (
	"context"
	"errors"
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

// TestUnitStartFailsOnLowBusVoltage reproduces the morning-peak incident: a
// start that the bus rejects must NOT be reported as running, the unit must
// stay off so dispatch can retry, and no load is booked against the unit.
func TestUnitStartFailsOnLowBusVoltage(t *testing.T) {
	bus := event.NewBus()
	u := NewUnit("U06", 250, bus)
	mon := dc.NewMonitor("U06-DC", dc.Thresholds{Over: 1800, Under: 900}, bus)
	mon.Sample(0) // dead bus -> undervoltage
	loadSvc := load.New(bus)
	rec := record.NewRecorder(t.TempDir(), bus)
	t.Cleanup(func() { _ = rec.Close() })
	ctx := context.Background()

	err := u.Start(ctx, mon, loadSvc, rec)
	if err == nil {
		t.Fatal("start on dead bus should fail")
	}
	if !errors.Is(err, ErrStartRejected) {
		t.Fatalf("err = %v, want ErrStartRejected", err)
	}
	if u.State() != UnitOff {
		t.Fatalf("state = %v, want off (must not read as running)", u.State())
	}
	if !u.StartedAt().IsZero() {
		t.Fatal("startedAt should be zero on failed start")
	}
	if u.RunningFor() != 0 {
		t.Fatal("running for should be zero on failed start")
	}
	if loadSvc.Total() != 0 {
		t.Fatalf("total load = %v, want 0 (no load booked on failed start)", loadSvc.Total())
	}
	if loadSvc.ByUnit("U06") != 0 {
		t.Fatalf("U06 load = %v, want 0", loadSvc.ByUnit("U06"))
	}
	if u.LastError() == "" {
		t.Fatal("last error should be recorded on failed start")
	}
	// Dispatch must be able to retry once the bus recovers.
	mon.Sample(1000)
	if err := u.Start(ctx, mon, loadSvc, rec); err != nil {
		t.Fatalf("retry start after bus recovery: %v", err)
	}
	if u.State() != UnitRunning {
		t.Fatalf("state = %v, want running after retry", u.State())
	}
}

func TestUnitStartFailsOnMissingMonitor(t *testing.T) {
	bus := event.NewBus()
	u := NewUnit("U07", 250, bus)
	loadSvc := load.New(bus)
	rec := record.NewRecorder(t.TempDir(), bus)
	t.Cleanup(func() { _ = rec.Close() })
	if err := u.Start(context.Background(), nil, loadSvc, rec); err == nil {
		t.Fatal("start with nil monitor should fail")
	}
	if u.State() != UnitOff {
		t.Fatalf("state = %v, want off after failed start", u.State())
	}
}
