package dc

import (
	"fmt"
	"sync"
	"time"

	"tractionpower/internal/event"
)

type VoltageState int

const (
	VoltageUnknown VoltageState = iota
	VoltageNormal
	VoltageOver
	VoltageLow
)

func (s VoltageState) String() string {
	switch s {
	case VoltageNormal:
		return "normal"
	case VoltageOver:
		return "overvoltage"
	case VoltageLow:
		return "undervoltage"
	case VoltageUnknown:
		return "unknown"
	default:
		return fmt.Sprintf("state(%d)", int(s))
	}
}

type Thresholds struct {
	Over  float64
	Under float64
}

type Measurement struct {
	ID      string
	Voltage float64
	State   VoltageState
	Seq     int64
	At      time.Time
}

type Sample struct {
	ID      string
	Voltage float64
	State   VoltageState
	Seq     int64
	At      time.Time
}

type Monitor struct {
	id         string
	thresholds Thresholds
	capacity   int
	bus        *event.Bus
	tripHook   func(Measurement)
	sampleHook func(Measurement)
	mu         sync.Mutex
	voltage    float64
	state      VoltageState
	seq        int64
	samples    []Sample
}

func NewMonitor(id string, thresholds Thresholds, bus *event.Bus) *Monitor {
	return &Monitor{
		id:         id,
		thresholds: thresholds,
		capacity:   512,
		bus:        bus,
	}
}

func (m *Monitor) ID() string {
	return m.id
}

func (m *Monitor) SetTripHook(fn func(Measurement)) {
	m.mu.Lock()
	m.tripHook = fn
	m.mu.Unlock()
}

func (m *Monitor) SetSampleHook(fn func(Measurement)) {
	m.mu.Lock()
	m.sampleHook = fn
	m.mu.Unlock()
}

func (m *Monitor) Sample(voltage float64) Measurement {
	m.mu.Lock()
	m.voltage = voltage
	m.seq++
	state := ClassifyVoltage(voltage, m.thresholds)
	m.state = state
	now := time.Now()
	ms := Measurement{
		ID:      m.id,
		Voltage: voltage,
		State:   state,
		Seq:     m.seq,
		At:      now,
	}
	m.samples = append(m.samples, Sample{
		ID:      m.id,
		Voltage: voltage,
		State:   state,
		Seq:     m.seq,
		At:      now,
	})
	if len(m.samples) > m.capacity {
		m.samples = m.samples[len(m.samples)-m.capacity:]
	}
	hook := m.tripHook
	sampleHook := m.sampleHook
	bus := m.bus
	m.mu.Unlock()
	if bus != nil {
		bus.Publish(event.Event{
			Kind:   event.KindMeasurement,
			UnitID: m.id,
			Payload: map[string]string{
				"voltage": fmt.Sprintf("%.2f", voltage),
				"state":   state.String(),
			},
		})
	}
	if hook != nil && state == VoltageOver {
		hook(ms)
	}
	if sampleHook != nil {
		sampleHook(ms)
	}
	return ms
}

func (m *Monitor) Voltage() float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.voltage
}

func (m *Monitor) State() VoltageState {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.state
}

func (m *Monitor) LastSeq() int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.seq
}

func (m *Monitor) History() []Sample {
	m.mu.Lock()
	defer m.mu.Unlock()
	rows := make([]Sample, len(m.samples))
	copy(rows, m.samples)
	return rows
}

func (m *Monitor) Snapshot() Measurement {
	m.mu.Lock()
	defer m.mu.Unlock()
	return Measurement{
		ID:      m.id,
		Voltage: m.voltage,
		State:   m.state,
		Seq:     m.seq,
		At:      time.Now(),
	}
}
