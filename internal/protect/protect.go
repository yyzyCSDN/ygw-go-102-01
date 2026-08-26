package protect

import (
	"context"
	"errors"
	"sync"
	"time"

	"tractionpower/internal/dc"
	"tractionpower/internal/event"
	"tractionpower/internal/unit"
)

type ProtectState int

const (
	ProtectArmed ProtectState = iota
	ProtectActing
	ProtectTripped
	ProtectHeld
	ProtectReset
)

func (s ProtectState) String() string {
	switch s {
	case ProtectActing:
		return "acting"
	case ProtectTripped:
		return "tripped"
	case ProtectHeld:
		return "held"
	case ProtectReset:
		return "reset"
	default:
		return "armed"
	}
}

var (
	ErrProtectBusy          = errors.New("protection is busy")
	ErrProtectNotTripped    = errors.New("protection is not tripped")
	ErrBreakerConfirmFailed = errors.New("breaker confirmation failed")
	ErrBreakerNotOpen       = errors.New("breaker is not open")
	ErrTripTimeout          = errors.New("trip confirmation timeout")
	ErrUnitNotReady         = errors.New("unit is not ready for power")
)

type Breaker interface {
	Position() dc.BreakerPos
	ConfirmOpen(ctx context.Context, timeout time.Duration) (bool, error)
	ConfirmClose(ctx context.Context, timeout time.Duration) (bool, error)
	Close() error
	Operations() int
}

type UnitStateSource interface {
	State() unit.UnitState
	LocalMode() bool
}

type Protect struct {
	id         string
	timeout    time.Duration
	bus        *event.Bus
	mu         sync.Mutex
	state      ProtectState
	lastReason string
	tripped    map[string]bool
}

func New(id string, timeout time.Duration, bus *event.Bus) *Protect {
	return &Protect{
		id:      id,
		timeout: timeout,
		bus:     bus,
		tripped: make(map[string]bool),
	}
}

func (p *Protect) ID() string {
	return p.id
}

func (p *Protect) State() ProtectState {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.state
}

func (p *Protect) LastReason() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.lastReason
}

func (p *Protect) ApplyState(s ProtectState) {
	p.mu.Lock()
	p.state = s
	p.mu.Unlock()
	p.publish(s, "recovery-apply", "")
}

func (p *Protect) IsTripped(unitID string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.tripped[unitID]
}

func (p *Protect) TripCount() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	count := 0
	for _, tripped := range p.tripped {
		if tripped {
			count++
		}
	}
	return count
}

func (p *Protect) publish(state ProtectState, action, unitID string) {
	if p.bus == nil {
		return
	}
	p.bus.Publish(event.Event{
		Kind:   event.KindProtect,
		UnitID: unitID,
		Payload: map[string]string{
			"state":  state.String(),
			"action": action,
			"reason": p.LastReason(),
		},
	})
}

// SendAllowed reports whether power may be sent to the unit after a restore.
// It reads the unit's live state through the supplied source so that, once the
// unit has been reset (e.g. back to UnitOff), the judgment uses the latest
// state instead of the stale stopping state cached at trip time. Reading the
// stale cache would keep blocking power even after the unit recovered.
func (p *Protect) SendAllowed(unitID string, source UnitStateSource) bool {
	if source == nil {
		return false
	}
	state := source.State()
	if state == unit.UnitStopping {
		return false
	}
	return true
}

func (p *Protect) requireBreakerOpen(ctx context.Context, breaker Breaker) error {
	if breaker.Position() == dc.BreakerOpen {
		return nil
	}
	confirmed, err := p.confirmOpenPosition(ctx, breaker)
	if err != nil {
		return err
	}
	if !confirmed {
		return ErrBreakerNotOpen
	}
	return nil
}

func (p *Protect) confirmOpenPosition(ctx context.Context, breaker Breaker) (bool, error) {
	attempts := 2
	var lastErr error
	for attempt := 0; attempt < attempts; attempt++ {
		confirmed, err := breaker.ConfirmOpen(ctx, p.timeout)
		if err == nil && confirmed {
			return true, nil
		}
		if err != nil {
			lastErr = err
		}
	}
	if lastErr != nil {
		return false, lastErr
	}
	return false, nil
}

func (p *Protect) abortTrip(unitID string, err error) {
	p.mu.Lock()
	p.state = ProtectArmed
	delete(p.tripped, unitID)
	p.mu.Unlock()
	p.publish(ProtectArmed, "trip-abort", unitID)
}

func (p *Protect) holdForLocal(unitID string) {
	p.mu.Lock()
	p.state = ProtectHeld
	p.mu.Unlock()
	p.publish(ProtectHeld, "local-hold", unitID)
}

func (p *Protect) releaseHold(unitID string) {
	p.mu.Lock()
	p.state = ProtectReset
	delete(p.tripped, unitID)
	p.mu.Unlock()
	p.publish(ProtectReset, "hold-released", unitID)
}
