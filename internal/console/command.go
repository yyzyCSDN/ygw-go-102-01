package console

import (
	"context"
	"errors"
	"time"

	"tractionpower/internal/dc"
	"tractionpower/internal/event"
	"tractionpower/internal/protect"
	"tractionpower/internal/unit"
)

var (
	ErrUnknownUnit      = errors.New("unknown unit")
	ErrUnknownProtect   = errors.New("unknown protection")
	ErrDuplicateCommand = errors.New("duplicate command")
)

func (c *Console) StartUnit(ctx context.Context, unitID string, mon *dc.Monitor, tracker unit.LoadTracker, writer unit.RecordWriter) error {
	u := c.Unit(unitID)
	if u == nil {
		return ErrUnknownUnit
	}
	c.mu.Lock()
	c.commands++
	c.mu.Unlock()
	return u.Start(ctx, mon, tracker, writer)
}

func (c *Console) StopUnit(ctx context.Context, unitID string, tracker unit.LoadTracker, writer unit.RecordWriter) error {
	u := c.Unit(unitID)
	if u == nil {
		return ErrUnknownUnit
	}
	c.mu.Lock()
	c.commands++
	c.mu.Unlock()
	return u.Stop(ctx, tracker, writer)
}

func (c *Console) SetLocal(unitID string, local bool) error {
	u := c.Unit(unitID)
	if u == nil {
		return ErrUnknownUnit
	}
	c.mu.Lock()
	c.commands++
	c.mu.Unlock()
	return u.SetLocal(local)
}

func (c *Console) TripProtect(ctx context.Context, unitID, reason string, breaker protect.Breaker) error {
	p := c.Protect(unitID)
	if p == nil {
		return ErrUnknownProtect
	}
	u := c.Unit(unitID)
	c.mu.Lock()
	c.commands++
	c.mu.Unlock()
	return p.Trip(ctx, breaker, u, unitID, reason)
}

func (c *Console) Restore(ctx context.Context, cmdID string, p *protect.Protect, breaker protect.Breaker, source protect.UnitStateSource, unitID string) error {
	if p == nil {
		return ErrUnknownProtect
	}
	if err := c.recordRestoreDispatch(cmdID); err != nil {
		return err
	}
	return p.Reset(ctx, breaker, source, unitID)
}

func (c *Console) recordRestoreDispatch(cmdID string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()
	c.pruneRestores(now)
	if _, seen := c.restoreSeen[cmdID]; seen {
		return ErrDuplicateCommand
	}
	c.restoreSeen[cmdID] = now
	c.restores++
	c.commands++
	return nil
}

func (c *Console) pruneRestores(now time.Time) {
	for id, at := range c.restoreSeen {
		if now.Sub(at) > c.restoreWindow {
			delete(c.restoreSeen, id)
		}
	}
}

func (c *Console) ReplayEvents(events []event.Event) {
	for _, e := range c.bus.ReplaySorted(events) {
		u := c.Unit(e.UnitID)
		if u == nil {
			continue
		}
		u.ApplyEvent(e)
	}
}
