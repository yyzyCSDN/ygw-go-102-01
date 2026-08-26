package dc_test

import (
	"context"
	"testing"
	"time"

	"tractionpower/internal/alarm"
	"tractionpower/internal/console"
	"tractionpower/internal/dc"
	"tractionpower/internal/event"
	"tractionpower/internal/load"
	"tractionpower/internal/protect"
	"tractionpower/internal/record"
	"tractionpower/internal/unit"
)

func TestDuplicateRestoreCommandIgnored(t *testing.T) {
	bus := event.NewBus()
	loadSvc := load.New(bus)
	mgr := alarm.NewManager("m", bus)
	rec := record.NewRecorder(t.TempDir(), bus)
	t.Cleanup(func() { _ = rec.Close() })
	c := console.New(dc.NewFleet(), loadSvc, mgr, rec, bus)
	u := unit.NewUnit("U01", 250, bus)
	applyRunning(u)
	p := protect.New("U01-PROT", time.Second, bus)
	breaker := dc.NewBreaker("U01-BRK", bus)
	c.RegisterUnit(u)
	c.RegisterProtect(p, "U01")
	p.ApplyState(protect.ProtectTripped)
	if err := breaker.Open(); err != nil {
		t.Fatalf("open breaker: %v", err)
	}
	ctx := context.Background()
	if err := c.Restore(ctx, "cmd-1", p, breaker, u, "U01"); err != nil {
		t.Fatalf("restore: %v", err)
	}
	_ = c.Restore(ctx, "cmd-1", p, breaker, u, "U01")
	if c.Summary().Restores != 1 {
		t.Fatalf("duplicate restore command executed %d times, want 1", c.Summary().Restores)
	}
}

func applyRunning(u *unit.Unit) {
	u.ApplyEvent(event.Event{Kind: event.KindUnitState, UnitID: u.ID(), Seq: 1, Payload: map[string]string{"state": "running"}})
}
