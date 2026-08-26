package unit

import (
	"time"

	"tractionpower/internal/event"
)

func (u *Unit) failStart(err error) {
	u.mu.Lock()
	u.state = UnitOff
	u.lastErr = err.Error()
	u.mu.Unlock()
	u.publish(UnitOff, "start-failed")
}

func (u *Unit) completeStart() {
	u.mu.Lock()
	u.state = UnitRunning
	u.startedAt = time.Now()
	u.mu.Unlock()
	u.publish(UnitRunning, "start-complete")
}

func (u *Unit) failStop(err error) {
	u.mu.Lock()
	u.state = UnitRunning
	u.lastErr = err.Error()
	u.mu.Unlock()
	u.publish(UnitRunning, "stop-failed")
}

func (u *Unit) completeStop() {
	u.mu.Lock()
	u.state = UnitOff
	u.mu.Unlock()
	u.publish(UnitOff, "stop-complete")
}

func (u *Unit) publish(state UnitState, action string) {
	if u.bus == nil {
		return
	}
	u.bus.Publish(event.Event{
		Kind:   event.KindUnitState,
		UnitID: u.ID(),
		Payload: map[string]string{
			"state":  state.String(),
			"action": action,
		},
	})
}

func (u *Unit) ApplyEvent(e event.Event) {
	if !u.shouldApply(e) {
		return
	}
	u.mu.Lock()
	u.lastSeq = e.Seq
	u.state = parseState(e.Payload["state"])
	u.mu.Unlock()
}

func (u *Unit) shouldApply(e event.Event) bool {
	if e.Kind != event.KindUnitState || e.UnitID != u.ID() {
		return false
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	return !event.IsStale(e, u.lastSeq)
}

func (u *Unit) LastEventSeq() int64 {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.lastSeq
}

func parseState(text string) UnitState {
	switch text {
	case "starting":
		return UnitStarting
	case "running":
		return UnitRunning
	case "stopping":
		return UnitStopping
	default:
		return UnitOff
	}
}
