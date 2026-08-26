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
	if !p.SendAllowed(unitID, source) {
		p.abortReset(unitID, ErrUnitNotReady)
		return ErrUnitNotReady
	}
	// 复归送电前必须确认断路器真的处于分位，否则断路器尚在合位就送电将造成短路。
	opened, err := breaker.ConfirmOpen(ctx, p.timeout)
	if err != nil || !opened {
		p.abortReset(unitID, ErrBreakerNotOpen)
		return ErrBreakerNotOpen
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
