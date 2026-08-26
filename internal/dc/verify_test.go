package dc_test

import (
	"context"
	"testing"
	"time"

	"tractionpower/internal/dc"
	"tractionpower/internal/event"
	"tractionpower/internal/protect"
	"tractionpower/internal/unit"
)

func TestProtectionUsesFreshUnitState(t *testing.T) {
	bus := event.NewBus()
	p := protect.New("U01-PROT", time.Second, bus)
	breaker := dc.NewBreaker("U01-BRK", bus)
	u := unit.NewUnit("U01", 250, bus)
	applyRunning(u)
	if err := breaker.Open(); err != nil {
		t.Fatalf("open breaker: %v", err)
	}
	if err := p.Trip(context.Background(), breaker, u, "U01", "overvoltage"); err != nil {
		t.Fatalf("trip: %v", err)
	}
	u.ApplyEvent(event.Event{Kind: event.KindUnitState, UnitID: "U01", Seq: 20, Payload: map[string]string{"state": "running"}})
	if err := p.Reset(context.Background(), breaker, u, "U01"); err != nil {
		t.Fatalf("restore after unit reset must use fresh unit state: %v", err)
	}
	if p.State() != protect.ProtectReset {
		t.Fatalf("state after restore = %v, want reset", p.State())
	}
}

func applyRunning(u *unit.Unit) {
	u.ApplyEvent(event.Event{Kind: event.KindUnitState, UnitID: u.ID(), Seq: 1, Payload: map[string]string{"state": "running"}})
}
