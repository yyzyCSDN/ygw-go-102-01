package load

import (
	"errors"
	"fmt"
	"sync"

	"tractionpower/internal/event"
)

var ErrNegativeLoad = errors.New("negative load is not allowed")

type Load struct {
	bus    *event.Bus
	mu     sync.Mutex
	total  float64
	byUnit map[string]float64
	calls  int
	peak   float64
}

func New(bus *event.Bus) *Load {
	return &Load{
		bus:    bus,
		byUnit: make(map[string]float64),
	}
}

func (l *Load) Track(unitID string, load float64) (float64, error) {
	if load < 0 {
		return 0, ErrNegativeLoad
	}
	l.mu.Lock()
	previous := l.byUnit[unitID]
	l.total += load - previous
	l.byUnit[unitID] = load
	l.calls++
	if l.total > l.peak {
		l.peak = l.total
	}
	total := l.total
	bus := l.bus
	l.mu.Unlock()
	if bus != nil {
		bus.Publish(event.Event{
			Kind:   event.KindTelemetry,
			UnitID: unitID,
			Payload: map[string]string{
				"metric": "load",
				"value":  fmt.Sprintf("%.1f", total),
			},
		})
	}
	return total, nil
}

func (l *Load) Release(unitID string, load float64) (float64, error) {
	if load < 0 {
		return 0, ErrNegativeLoad
	}
	l.mu.Lock()
	current := l.byUnit[unitID]
	release := load
	if release > current {
		release = current
	}
	l.total -= release
	l.byUnit[unitID] = current - release
	l.calls++
	total := l.total
	bus := l.bus
	l.mu.Unlock()
	if bus != nil {
		bus.Publish(event.Event{
			Kind:   event.KindTelemetry,
			UnitID: unitID,
			Payload: map[string]string{
				"metric": "load",
				"value":  fmt.Sprintf("%.1f", total),
			},
		})
	}
	return total, nil
}

func (l *Load) Total() float64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.total
}

func (l *Load) Peak() float64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.peak
}

func (l *Load) UnitCount() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.byUnit)
}

func (l *Load) ByUnit(unitID string) float64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.byUnit[unitID]
}

func (l *Load) Calls() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.calls
}
