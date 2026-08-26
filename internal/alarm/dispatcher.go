package alarm

import "sync"

type Fanout struct {
	mu    sync.Mutex
	sinks []Sink
}

func NewFanout() *Fanout {
	return &Fanout{}
}

func (f *Fanout) Add(sink Sink) {
	f.mu.Lock()
	f.sinks = append(f.sinks, sink)
	f.mu.Unlock()
}

func (f *Fanout) Dispatch(alert Alert) {
	f.mu.Lock()
	sinks := make([]Sink, len(f.sinks))
	copy(sinks, f.sinks)
	f.mu.Unlock()
	for _, sink := range sinks {
		sink.Dispatch(alert)
	}
}
