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
