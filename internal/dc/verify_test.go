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

func TestBreakerConfirmTimeoutNotSuccess(t *testing.T) {
	bus := event.NewBus()
	p := protect.New("U01-PROT", 60*time.Millisecond, bus)
	breaker := &stallBreaker{Breaker: dc.NewBreaker("U01-BRK", bus)}
	u := unit.NewUnit("U01", 250, bus)
	applyRunning(u)
	ctx := context.Background()
	err := p.Trip(ctx, breaker, u, "U01", "overvoltage")
	if err == nil {
		t.Fatal("a timed-out breaker confirmation must not be reported as success")
	}
	if p.State() == protect.ProtectTripped {
		t.Fatal("breaker never moved; the trip must not be recorded as completed")
	}
}

func applyRunning(u *unit.Unit) {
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
