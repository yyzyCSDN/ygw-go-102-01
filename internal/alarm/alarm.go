package alarm

import (
	"fmt"
	"sync"
	"time"

	"tractionpower/internal/event"
)

type Alert struct {
	Seq    int64
	ID     string
	Kind   string
	UnitID string
	Level  string
	Detail string
	At     time.Time
}

type Sink interface {
	Dispatch(alert Alert)
}

type Manager struct {
	id         string
	bus        *event.Bus
	dispatcher Sink
	mu         sync.Mutex
	seq        int64
	alerts     []Alert
	cap        int
}

func NewManager(id string, bus *event.Bus) *Manager {
	return &Manager{
		id:     id,
		bus:    bus,
		alerts: make([]Alert, 0, 64),
		cap:    512,
	}
}

func (m *Manager) SetDispatcher(sink Sink) {
	m.mu.Lock()
	m.dispatcher = sink
	m.mu.Unlock()
}

func (m *Manager) Evaluate(kind, unitID, level, detail string) Alert {
	m.mu.Lock()
	m.seq++
	alert := Alert{
		Seq:    m.seq,
		ID:     fmt.Sprintf("%s-%06d", m.id, m.seq),
		Kind:   kind,
		UnitID: unitID,
		Level:  level,
		Detail: detail,
		At:     time.Now(),
	}
	m.alerts = append(m.alerts, alert)
	if len(m.alerts) > m.cap {
		m.alerts = m.alerts[len(m.alerts)-m.cap:]
	}
	dispatcher := m.dispatcher
	bus := m.bus
	m.mu.Unlock()
	if bus != nil {
		bus.Publish(event.Event{
			Kind:   event.KindAlert,
			UnitID: unitID,
			Payload: map[string]string{
				"alert": alert.ID,
				"level": level,
				"kind":  kind,
			},
		})
	}
	if dispatcher != nil {
		dispatcher.Dispatch(alert)
	}
	return alert
}

func (m *Manager) Alerts() []Alert {
	m.mu.Lock()
	defer m.mu.Unlock()
	rows := make([]Alert, len(m.alerts))
	copy(rows, m.alerts)
	return rows
}

func (m *Manager) Count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.alerts)
}

func (m *Manager) Latest() *Alert {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.alerts) == 0 {
		return nil
	}
	alert := m.alerts[len(m.alerts)-1]
	return &alert
}

func (m *Manager) SetCap(n int) {
	if n < 16 {
		n = 16
	}
	m.mu.Lock()
	m.cap = n
	m.mu.Unlock()
}
