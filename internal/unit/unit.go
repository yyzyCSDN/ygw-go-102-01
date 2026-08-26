package unit

import (
	"errors"
	"sync"
	"time"

	"tractionpower/internal/event"
)

type UnitState int

const (
	UnitOff UnitState = iota
	UnitStarting
	UnitRunning
	UnitStopping
)

func (s UnitState) String() string {
	switch s {
	case UnitStarting:
		return "starting"
	case UnitRunning:
		return "running"
	case UnitStopping:
		return "stopping"
	default:
		return "off"
	}
}

var (
	ErrUnitBusy       = errors.New("unit is busy")
	ErrUnitNotRunning = errors.New("unit is not running")
	ErrStartRejected  = errors.New("start rejected by bus voltage")
)

type Unit struct {
	id        string
	ratedLoad float64
	bus       *event.Bus
	mu        sync.Mutex
	state     UnitState
	local     bool
	lastErr   string
	lastSeq   int64
	startedAt time.Time
}

func NewUnit(id string, ratedLoad float64, bus *event.Bus) *Unit {
	return &Unit{
		id:        id,
		ratedLoad: ratedLoad,
		bus:       bus,
		state:     UnitOff,
	}
}

func (u *Unit) ID() string {
	return u.id
}

func (u *Unit) RatedLoad() float64 {
	return u.ratedLoad
}

func (u *Unit) State() UnitState {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.state
}

func (u *Unit) LocalMode() bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.local
}

func (u *Unit) LastError() string {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.lastErr
}

func (u *Unit) StartedAt() time.Time {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.startedAt
}

func (u *Unit) RunningFor() time.Duration {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.state != UnitRunning {
		return 0
	}
	return time.Since(u.startedAt)
}

func (u *Unit) SetLocal(local bool) error {
	u.mu.Lock()
	u.local = local
	state := u.state
	u.mu.Unlock()
	action := "local-off"
	if local {
		action = "local-on"
	}
	u.publish(state, action)
	return nil
}
