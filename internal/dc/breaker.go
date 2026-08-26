package dc

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"tractionpower/internal/event"
)

type BreakerPos int

const (
	BreakerClosed BreakerPos = iota
	BreakerOpen
	BreakerUnknown
)

func (p BreakerPos) String() string {
	switch p {
	case BreakerOpen:
		return "open"
	case BreakerClosed:
		return "closed"
	case BreakerUnknown:
		return "unknown"
	default:
		return fmt.Sprintf("position(%d)", int(p))
	}
}

var (
	ErrBreakerAlreadyOpen   = errors.New("breaker is already open")
	ErrBreakerAlreadyClosed = errors.New("breaker is already closed")
)

type Breaker struct {
	id  string
	bus *event.Bus
	mu  sync.Mutex
	pos BreakerPos
	ops int
}

func NewBreaker(id string, bus *event.Bus) *Breaker {
	return &Breaker{id: id, pos: BreakerClosed, bus: bus}
}

func (b *Breaker) ID() string {
	return b.id
}

func (b *Breaker) Position() BreakerPos {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.pos
}

func (b *Breaker) Operations() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.ops
}

func (b *Breaker) Open() error {
	b.mu.Lock()
	if b.pos == BreakerOpen {
		b.mu.Unlock()
		return ErrBreakerAlreadyOpen
	}
	b.pos = BreakerOpen
	b.ops++
	bus := b.bus
	b.mu.Unlock()
	b.publish(bus, "open")
	return nil
}

func (b *Breaker) Close() error {
	b.mu.Lock()
	if b.pos == BreakerClosed {
		b.mu.Unlock()
		return ErrBreakerAlreadyClosed
	}
	b.pos = BreakerClosed
	b.ops++
	bus := b.bus
	b.mu.Unlock()
	b.publish(bus, "close")
	return nil
}

func (b *Breaker) ConfirmOpen(ctx context.Context, timeout time.Duration) (bool, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.pos == BreakerOpen {
		return true, nil
	}
	return false, nil
}

func (b *Breaker) ConfirmClose(ctx context.Context, timeout time.Duration) (bool, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.pos == BreakerClosed {
		return true, nil
	}
	return false, nil
}

func (b *Breaker) publish(bus *event.Bus, action string) {
	if bus == nil {
		return
	}
	bus.Publish(event.Event{
		Kind:   event.KindBreaker,
		UnitID: b.id,
		Payload: map[string]string{
			"action":   action,
			"position": b.Position().String(),
		},
	})
}
