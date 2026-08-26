package record

import (
	"fmt"
	"os"
	"sync"
	"time"

	"tractionpower/internal/event"
)

type Record struct {
	Seq         int64
	Kind        string
	UnitID      string
	Detail      string
	Fingerprint string
	At          time.Time
}

type Recorder struct {
	dir             string
	bus             *event.Bus
	mu              sync.Mutex
	active          int
	entries         int
	seq             int64
	lastFingerprint string
	last            Record
	openFile        *os.File
}

func NewRecorder(dir string, bus *event.Bus) *Recorder {
	return &Recorder{dir: dir, bus: bus}
}

func (r *Recorder) Append(kind, unitID, detail string) error {
	r.mu.Lock()
	r.seq++
	rec := Record{
		Seq:         r.seq,
		Kind:        kind,
		UnitID:      unitID,
		Detail:      detail,
		Fingerprint: Fingerprint([]byte(detail)),
		At:          time.Now(),
	}
	if err := r.write(rec); err != nil {
		r.mu.Unlock()
		return err
	}
	r.entries++
	r.lastFingerprint = rec.Fingerprint
	r.last = rec
	bus := r.bus
	r.mu.Unlock()
	if bus != nil {
		bus.Publish(event.Event{
			Kind:   event.KindRecord,
			UnitID: unitID,
			Payload: map[string]string{
				"seq":  fmt.Sprintf("%d", rec.Seq),
				"kind": kind,
			},
		})
	}
	return nil
}

func (r *Recorder) write(rec Record) error {
	f, err := r.openOrReuse()
	if err != nil {
		return err
	}
	r.active++
	_, writeErr := fmt.Fprintf(f, "%d|%s|%s|%s|%s\n", rec.Seq, rec.Kind, rec.UnitID, rec.Detail, rec.Fingerprint)
	return writeErr
}

func (r *Recorder) Entries() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.entries
}

func (r *Recorder) LastFingerprint() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.lastFingerprint
}

func (r *Recorder) Active() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.active
}

func (r *Recorder) Latest() *Record {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.seq == 0 {
		return nil
	}
	copy := r.last
	return &copy
}
