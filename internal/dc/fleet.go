package dc

import (
	"errors"
	"sort"
	"sync"
)

var ErrMonitorExists = errors.New("monitor already registered")

type Fleet struct {
	mu       sync.Mutex
	monitors map[string]*Monitor
}

func NewFleet() *Fleet {
	return &Fleet{monitors: make(map[string]*Monitor)}
}

func (f *Fleet) Register(m *Monitor) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, exists := f.monitors[m.ID()]; exists {
		return ErrMonitorExists
	}
	f.monitors[m.ID()] = m
	return nil
}

func (f *Fleet) Get(id string) *Monitor {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.monitors[id]
}

func (f *Fleet) All() []*Monitor {
	f.mu.Lock()
	defer f.mu.Unlock()
	rows := make([]*Monitor, 0, len(f.monitors))
	for _, m := range f.monitors {
		rows = append(rows, m)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].ID() < rows[j].ID() })
	return rows
}

func (f *Fleet) Count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.monitors)
}
