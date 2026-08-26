package protect

import (
	"context"
	"testing"
	"time"

	"tractionpower/internal/dc"
	"tractionpower/internal/event"
	"tractionpower/internal/unit"
)

func TestTripConfirmHappyPath(t *testing.T) {
	bus := event.NewBus()
	p := New("U01-PROT", time.Second, bus)
	breaker := dc.NewBreaker("U01-BRK", bus)
	u := unit.NewUnit("U01", 250, bus)
	applyRunning(u, bus)
	if err := breaker.Open(); err != nil {
		t.Fatalf("open: %v", err)
	}
	if err := p.Trip(context.Background(), breaker, u, "U01", "overvoltage"); err != nil {
		t.Fatalf("trip: %v", err)
	}
	if p.State() != ProtectTripped {
		t.Fatalf("state = %v, want tripped", p.State())
	}
	if !p.IsTripped("U01") {
		t.Fatal("unit should be marked tripped")
	}
	if p.LastReason() != "overvoltage" {
		t.Fatalf("reason = %q", p.LastReason())
	}
}

func TestResetHappyPath(t *testing.T) {
	bus := event.NewBus()
	p := New("U02-PROT", time.Second, bus)
	breaker := dc.NewBreaker("U02-BRK", bus)
	u := unit.NewUnit("U02", 250, bus)
	applyRunning(u, bus)
	p.ApplyState(ProtectTripped)
	if err := breaker.Open(); err != nil {
		t.Fatalf("open: %v", err)
	}
	if err := p.Reset(context.Background(), breaker, u, "U02"); err != nil {
		t.Fatalf("reset: %v", err)
	}
	if p.State() != ProtectReset {
		t.Fatalf("state = %v, want reset", p.State())
	}
	if breaker.Position() != dc.BreakerClosed {
		t.Fatalf("breaker position = %v, want closed", breaker.Position())
	}
	if breaker.Operations() != 2 {
		t.Fatalf("operations = %d, want 2", breaker.Operations())
	}
}

func TestTripBusyWhileTripped(t *testing.T) {
	bus := event.NewBus()
	p := New("U03-PROT", time.Second, bus)
	breaker := dc.NewBreaker("U03-BRK", bus)
	u := unit.NewUnit("U03", 250, bus)
	applyRunning(u, bus)
	p.ApplyState(ProtectTripped)
	if err := p.Trip(context.Background(), breaker, u, "U03", "overvoltage"); err == nil {
		t.Fatal("trip while tripped should fail")
	}
}

func TestResetRequiresTrippedState(t *testing.T) {
	bus := event.NewBus()
	p := New("U04-PROT", time.Second, bus)
	breaker := dc.NewBreaker("U04-BRK", bus)
	u := unit.NewUnit("U04", 250, bus)
	applyRunning(u, bus)
	if err := breaker.Open(); err != nil {
		t.Fatalf("open: %v", err)
	}
	if err := p.Reset(context.Background(), breaker, u, "U04"); err == nil {
		t.Fatal("reset while armed should fail")
	}
}

func TestResetRejectedWhenBreakerNotOpen(t *testing.T) {
	bus := event.NewBus()
	p := New("U06-PROT", time.Second, bus)
	breaker := dc.NewBreaker("U06-BRK", bus)
	u := unit.NewUnit("U06", 250, bus)
	applyRunning(u, bus)
	// 断路器仍在合位（跳闸未真正分断），复归送电必须被拒。
	p.ApplyState(ProtectTripped)
	if err := p.Reset(context.Background(), breaker, u, "U06"); err == nil {
		t.Fatal("reset with breaker closed should be rejected")
	}
	if p.State() != ProtectTripped {
		t.Fatalf("state = %v, want tripped after rejected reset", p.State())
	}
	if breaker.Position() != dc.BreakerClosed {
		t.Fatalf("breaker position = %v, want closed (no close allowed)", breaker.Position())
	}
	if breaker.Operations() != 0 {
		t.Fatalf("operations = %d, want 0 (no close should occur)", breaker.Operations())
	}
}

func TestTripCount(t *testing.T) {
	bus := event.NewBus()
	p := New("U05-PROT", time.Second, bus)
	p.ApplyState(ProtectTripped)
	if p.TripCount() != 0 {
		t.Fatalf("trip count = %d, want 0", p.TripCount())
	}
	p.mu.Lock()
	p.tripped["U05"] = true
	p.mu.Unlock()
	if p.TripCount() != 1 {
		t.Fatalf("trip count = %d, want 1", p.TripCount())
	}
}

func applyRunning(u *unit.Unit, bus *event.Bus) {
	u.ApplyEvent(event.Event{Kind: event.KindUnitState, UnitID: u.ID(), Seq: 1, Payload: map[string]string{"state": "running"}})
}
