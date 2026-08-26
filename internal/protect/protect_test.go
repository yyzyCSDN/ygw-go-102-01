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

// hangingBreaker mimics a real breaker whose position confirmation never
// arrives within the trip timeout: ConfirmOpen blocks on the request context
// until it is cancelled, so the protect must time out.
type hangingBreaker struct {
	pos dc.BreakerPos
	ops int
}

func (b *hangingBreaker) Position() dc.BreakerPos        { return b.pos }
func (b *hangingBreaker) Operations() int             { return b.ops }
func (b *hangingBreaker) Close() error                { return nil }
func (b *hangingBreaker) Open() error                  { return nil }
func (b *hangingBreaker) ConfirmOpen(ctx context.Context, timeout time.Duration) (bool, error) {
	<-ctx.Done()
	return false, ctx.Err()
}
func (b *hangingBreaker) ConfirmClose(ctx context.Context, timeout time.Duration) (bool, error) {
	<-ctx.Done()
	return false, ctx.Err()
}

// TestTripTimeoutResetsToArmed reproduces the reported defect: when breaker
// position confirmation times out, the protect must return to armed (not stay
// stuck in "acting"), so a re-trip is not rejected as busy and reset is allowed.
func TestTripTimeoutResetsToArmed(t *testing.T) {
	bus := event.NewBus()
	p := New("U06-PROT", 50*time.Millisecond, bus)
	u := unit.NewUnit("U06", 250, bus)
	applyRunning(u, bus)
	breaker := &hangingBreaker{}

	err := p.Trip(context.Background(), breaker, u, "U06", "overvoltage")
	if err != ErrTripTimeout {
		t.Fatalf("trip err = %v, want ErrTripTimeout", err)
	}
	if p.State() != ProtectArmed {
		t.Fatalf("state = %v, want armed after timeout", p.State())
	}

	// The previously wedged behavior: a second trip is rejected as busy and
	// reset is rejected as not-tripped. Both must now succeed.
	if err := p.Trip(context.Background(), breaker, u, "U06", "overvoltage"); err != ErrTripTimeout {
		t.Fatalf("re-trip err = %v, want ErrTripTimeout (not busy)", err)
	}
	if p.State() != ProtectArmed {
		t.Fatalf("state = %v, want armed after re-trip timeout", p.State())
	}
	// Reset from armed should report not-tripped (not be ignored silently), and
	// crucially must not be blocked by a wedged acting state.
	if err := p.Reset(context.Background(), breaker, u, "U06"); err != ErrProtectNotTripped {
		t.Fatalf("reset err = %v, want ErrProtectNotTripped", err)
	}
}

// TestTripConfirmFailedResetsToArmed covers the sibling path where the breaker
// reports a definitive "not open" instead of timing out: the protect must also
// return to armed so the operator is not forced to restart.
func TestTripConfirmFailedResetsToArmed(t *testing.T) {
	bus := event.NewBus()
	p := New("U07-PROT", time.Second, bus)
	u := unit.NewUnit("U07", 250, bus)
	applyRunning(u, bus)
	breaker := dc.NewBreaker("U07-BRK", bus) // stays closed -> ConfirmOpen returns false immediately

	err := p.Trip(context.Background(), breaker, u, "U07", "overvoltage")
	if err != ErrBreakerConfirmFailed {
		t.Fatalf("trip err = %v, want ErrBreakerConfirmFailed", err)
	}
	if p.State() != ProtectArmed {
		t.Fatalf("state = %v, want armed after confirm failure", p.State())
	}
}
