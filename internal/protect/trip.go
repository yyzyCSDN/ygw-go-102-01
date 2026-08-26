package protect

import (
	"context"
	"time"
)

type confirmResult struct {
	confirmed bool
	err       error
}

func (p *Protect) waitConfirm(ctx context.Context, breaker Breaker) (bool, error) {
	waitCtx, cancel := context.WithCancel(ctx)
	p.registerWait(waitCtx, cancel)
	result := make(chan confirmResult, 1)
	go func() {
		confirmed, err := breaker.ConfirmOpen(waitCtx, p.timeout)
		result <- confirmResult{confirmed: confirmed, err: err}
	}()
	select {
	case res := <-result:
		p.releaseWait()
		return res.confirmed, res.err
	case <-time.After(p.timeout):
		// Confirmation did not arrive in time: cancel the outstanding
		// ConfirmOpen goroutine so the wait cannot linger, then surface the
		// timeout to the caller. Trip() is responsible for resetting state.
		p.releaseWait()
		return false, ErrTripTimeout
	}
}

func (p *Protect) Trip(ctx context.Context, breaker Breaker, source UnitStateSource, unitID string, reason string) error {
	p.mu.Lock()
	if p.state == ProtectActing || p.state == ProtectTripped {
		p.mu.Unlock()
		return ErrProtectBusy
	}
	p.state = ProtectActing
	p.lastReason = reason
	p.mu.Unlock()
	p.publish(ProtectActing, "trip-start", unitID)
	if source != nil && source.LocalMode() {
		p.holdForLocal(unitID)
		return nil
	}
	confirmed, err := p.waitConfirm(ctx, breaker)
	if err != nil || !confirmed {
		// The trip did not complete (timeout or breaker never confirmed open).
		// Return to armed so the operator can re-trip without a restart;
		// otherwise the protect stays stuck in "acting" and reset is ignored.
		p.abortTrip(unitID)
		return p.waitOutcome(err)
	}
	p.mu.Lock()
	p.state = ProtectTripped
	if source != nil {
		p.tripped[unitID] = true
	}
	p.mu.Unlock()
	p.publish(ProtectTripped, "trip-complete", unitID)
	return nil
}

func (p *Protect) waitOutcome(err error) error {
	if err != nil {
		return ErrTripTimeout
	}
	return ErrBreakerConfirmFailed
}

// abortTrip restores the protect to armed after a trip failed to confirm, so a
// subsequent trip is not rejected as busy and the flow is not wedged in acting.
func (p *Protect) abortTrip(unitID string) {
	p.mu.Lock()
	p.state = ProtectArmed
	p.mu.Unlock()
	p.publish(ProtectArmed, "trip-aborted", unitID)
}
