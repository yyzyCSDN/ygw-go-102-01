package dc_test

import (
	"testing"
	"time"

	"tractionpower/internal/alarm"
	"tractionpower/internal/event"
	"tractionpower/internal/protect"
	"tractionpower/internal/unit"
)

func TestRecoveryRebuildsFromLiveUnitState(t *testing.T) {
	bus := event.NewBus()
	p := protect.New("U01-PROT", time.Second, bus)
	u := unit.NewUnit("U01", 250, bus)
	applyRunning(u)
	targets := map[string]*protect.Protect{"U01": p}
	mgr := alarm.NewManager("m", bus)
	snapshot := map[string]protect.ProtectState{"U01": protect.ProtectTripped}
	live := func(id string) bool { return false }
	mgr.Rebuild(snapshot, live, []*unit.Unit{u}, targets)
	if p.State() == protect.ProtectTripped {
		t.Fatal("recovery must rebuild protection from live unit state, not the stale snapshot")
	}
}

func applyRunning(u *unit.Unit) {
	u.ApplyEvent(event.Event{Kind: event.KindUnitState, UnitID: u.ID(), Seq: 1, Payload: map[string]string{"state": "running"}})
}
