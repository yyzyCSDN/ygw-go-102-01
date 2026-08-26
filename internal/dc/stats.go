package dc

import "sync"

func ClassifyVoltage(voltage float64, t Thresholds) VoltageState {
	if voltage >= t.Over {
		return VoltageOver
	}
	if voltage <= t.Under {
		return VoltageLow
	}
	return VoltageNormal
}

type Stats struct {
	Samples   int
	OverCount int
	LowCount  int
	Peak      float64
	Minimum   float64
	Last      VoltageState
}

type statCounter struct {
	mu    sync.Mutex
	stats Stats
}

func (s *statCounter) observe(sample Sample) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stats.Samples++
	if sample.State == VoltageOver {
		s.stats.OverCount++
	}
	if sample.State == VoltageLow {
		s.stats.LowCount++
	}
	if s.stats.Samples == 1 || sample.Voltage > s.stats.Peak {
		s.stats.Peak = sample.Voltage
	}
	if s.stats.Samples == 1 || sample.Voltage < s.stats.Minimum {
		s.stats.Minimum = sample.Voltage
	}
	s.stats.Last = sample.State
}

func (s *statCounter) snapshot() Stats {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.stats
}

type Tracker struct {
	counter *statCounter
}

func NewTracker() *Tracker {
	return &Tracker{counter: &statCounter{}}
}

func (t *Tracker) Observe(sample Sample) {
	t.counter.observe(sample)
}

func (t *Tracker) Stats() Stats {
	return t.counter.snapshot()
}
