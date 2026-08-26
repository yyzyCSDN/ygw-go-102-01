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

func TestTripWaitCancelledOnTimeout(t *testing.T) {
	bus := event.NewBus()
	p := protect.New("U01-PROT", 60*time.Millisecond, bus)
	breaker := &stallBreaker{Breaker: dc.NewBreaker("U01-BRK", bus)}
	u := unit.NewUnit("U01", 250, bus)
	applyRunningState(u)
	ctx := context.Background()
	err := p.Trip(ctx, breaker, u, "U01", "overvoltage")
	if err == nil {
		t.Fatal("trip must fail when breaker confirmation times out")
	}
	if p.State() == protect.ProtectActing {
		t.Fatal("trip must not stay stuck in acting after timeout")
	}
	if err := breaker.Open(); err != nil {
		t.Fatalf("open breaker: %v", err)
	}
	if err := p.Trip(ctx, breaker, u, "U01", "overvoltage"); err != nil {
		t.Fatalf("re-trip after timeout must be allowed: %v", err)
	}
	if p.State() != protect.ProtectTripped {
		t.Fatalf("state after re-trip = %v, want tripped", p.State())
	}
}

func applyRunningState(u *unit.Unit) {
	u.ApplyEvent(event.Event{Kind: event.KindUnitState, UnitID: u.ID(), Seq: 1, Payload: map[string]string{"state": "running"}})
}

type stallBreaker struct {
	*dc.Breaker
}

func (s *stallBreaker) ConfirmOpen(ctx context.Context, timeout time.Duration) (bool, error) {
	if s.Position() == dc.BreakerOpen {
		return true, nil
	}
	select {
	case <-ctx.Done():
		return false, ctx.Err()
	case <-time.After(10 * time.Second):
		return false, nil
	}
}
