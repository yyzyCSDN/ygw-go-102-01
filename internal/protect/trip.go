package protect

import (
	"context"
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
		p.completeTrip(unitID, reason)
		return nil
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

func (p *Protect) completeTrip(unitID string, reason string) {
	p.mu.Lock()
	p.state = ProtectTripped
	p.lastReason = reason
	p.tripped[unitID] = true
	p.mu.Unlock()
	p.publish(ProtectTripped, "trip-complete", unitID)
}
