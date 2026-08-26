package protect

import (
	"context"

	"tractionpower/internal/unit"
)

type confirmResult struct {
	confirmed bool
	err       error
}

func (p *Protect) waitConfirm(ctx context.Context, breaker Breaker) (bool, error) {
	waitCtx, cancel := context.WithTimeout(ctx, p.timeout)
	defer cancel()
	result := make(chan confirmResult, 1)
	go func() {
		confirmed, err := breaker.ConfirmOpen(waitCtx, p.timeout)
		result <- confirmResult{confirmed: confirmed, err: err}
	}()
	select {
	case res := <-result:
		return res.confirmed, res.err
	case <-waitCtx.Done():
		return false, waitCtx.Err()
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
		p.abortTrip(unitID, err)
		return p.waitOutcome(err)
	}
	p.mu.Lock()
	p.state = ProtectTripped
	if source != nil {
		p.tripped[unitID] = true
		p.staleCache[unitID] = unit.UnitStopping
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
