package event

import (
	"reflect"
	"sort"
	"sync"
	"time"
)

type Kind string

const (
	KindMeasurement Kind = "measurement"
	KindUnitState   Kind = "unit-state"
	KindProtect     Kind = "protect"
	KindBreaker     Kind = "breaker"
	KindAlert       Kind = "alert"
	KindRecord      Kind = "record"
	KindTelemetry   Kind = "telemetry"
)

type Event struct {
	Seq     int64
	Kind    Kind
	UnitID  string
	Payload map[string]string
	At      time.Time
}

type Handler func(Event)

type Bus struct {
	mu      sync.RWMutex
	seq     int64
	subs    map[Kind][]Handler
	history []Event
	cap     int
}

func NewBus() *Bus {
	return &Bus{subs: make(map[Kind][]Handler), cap: 512}
}

func (b *Bus) SetCap(n int) {
	if n < 16 {
		n = 16
	}
	b.mu.Lock()
	b.cap = n
	b.mu.Unlock()
}

func (b *Bus) Capacity() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.cap
}

func (b *Bus) Publish(e Event) {
	b.mu.Lock()
	b.seq++
	e.Seq = b.seq
	if e.At.IsZero() {
		e.At = time.Now()
	}
	b.history = append(b.history, e)
	if len(b.history) > b.cap {
		b.history = b.history[len(b.history)-b.cap:]
	}
	handlers := make([]Handler, 0, 8)
	for _, h := range b.subs[e.Kind] {
		handlers = append(handlers, h)
	}
	b.mu.Unlock()
	for _, h := range handlers {
		h(e)
	}
}

func (b *Bus) Subscribe(kind Kind, h Handler) func() {
	b.mu.Lock()
	b.subs[kind] = append(b.subs[kind], h)
	b.mu.Unlock()
	return func() {
		b.mu.Lock()
		handlers := b.subs[kind]
		for i, existing := range handlers {
			if sameHandler(existing, h) {
				b.subs[kind] = append(handlers[:i], handlers[i+1:]...)
				break
			}
		}
		b.mu.Unlock()
	}
}

func sameHandler(left Handler, right Handler) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return reflect.ValueOf(left).Pointer() == reflect.ValueOf(right).Pointer()
}

func (b *Bus) History(kind Kind, from int64) []Event {
	b.mu.RLock()
	defer b.mu.RUnlock()
	rows := make([]Event, 0, 16)
	for _, e := range b.history {
		if e.Kind != kind {
			continue
		}
		if e.Seq <= from {
			continue
		}
		rows = append(rows, e)
	}
	return rows
}

func (b *Bus) Recent(kind Kind, n int) []Event {
	b.mu.RLock()
	defer b.mu.RUnlock()
	rows := make([]Event, 0, n)
	for i := len(b.history) - 1; i >= 0 && len(rows) < n; i-- {
		e := b.history[i]
		if e.Kind != kind {
			continue
		}
		rows = append(rows, e)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Seq < rows[j].Seq })
	return rows
}

func (b *Bus) Count(kind Kind) int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	count := 0
	for _, e := range b.history {
		if e.Kind == kind {
			count++
		}
	}
	return count
}

func (b *Bus) LatestSeq() int64 {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.seq
}

func IsStale(e Event, lastSeq int64) bool {
	return e.Seq <= lastSeq
}

func (b *Bus) ReplaySorted(events []Event) []Event {
	rows := make([]Event, len(events))
	copy(rows, events)
	sort.Slice(rows, func(i, j int) bool { return rows[i].Seq < rows[j].Seq })
	return rows
}
