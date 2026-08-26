package protect

import (
	"context"
)

func (p *Protect) Reset(ctx context.Context, breaker Breaker, source UnitStateSource, unitID string) error {
	p.mu.Lock()
	if p.state != ProtectTripped && p.state != ProtectHeld {
		p.mu.Unlock()
		return ErrProtectNotTripped
	}
	held := p.state == ProtectHeld
	p.state = ProtectActing
	p.mu.Unlock()
	p.publish(ProtectActing, "reset-start", unitID)
	if held {
		p.releaseHold(unitID)
		return nil
	}
	if err := p.requireBreakerOpen(ctx, breaker); err != nil {
		p.abortReset(unitID, err)
		return err
	}
	if !p.SendAllowed(unitID, source) {
		p.abortReset(unitID, ErrUnitNotReady)
		return ErrUnitNotReady
	}
	if err := breaker.Close(); err != nil {
		p.abortReset(unitID, err)
		return err
	}
	confirmed, err := breaker.ConfirmClose(ctx, p.timeout)
	if err != nil || !confirmed {
		p.abortReset(unitID, ErrBreakerConfirmFailed)
		return ErrBreakerConfirmFailed
	}
	p.mu.Lock()
	p.state = ProtectReset
	delete(p.tripped, unitID)
	p.mu.Unlock()
	p.publish(ProtectReset, "reset-complete", unitID)
	return nil
}

func (p *Protect) abortReset(unitID string, err error) {
	p.mu.Lock()
	p.state = ProtectTripped
	p.mu.Unlock()
	p.publish(ProtectTripped, "reset-rejected", unitID)
}
