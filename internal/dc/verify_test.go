package dc_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"tractionpower/internal/dc"
	"tractionpower/internal/event"
	"tractionpower/internal/protect"
	"tractionpower/internal/unit"
)

func TestBreakerOpenRequiredBeforeRestore(t *testing.T) {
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
	if err := breaker.Close(); err != nil {
		t.Fatalf("close breaker: %v", err)
	}
	before := breaker.Operations()
	err := p.Reset(context.Background(), breaker, u, "U01")
	if err == nil {
		t.Fatal("restore must be rejected while the breaker is closed")
	}
	if !errors.Is(err, protect.ErrBreakerNotOpen) {
		t.Fatalf("rejection must come from the breaker-open gate, got %v", err)
	}
	if breaker.Operations() != before {
		t.Fatal("breaker must not operate when restore is rejected")
	}
}

func applyRunning(u *unit.Unit) {
	u.ApplyEvent(event.Event{Kind: event.KindUnitState, UnitID: u.ID(), Seq: 1, Payload: map[string]string{"state": "running"}})
}
