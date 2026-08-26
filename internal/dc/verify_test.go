package dc_test

import (
	"testing"

	"tractionpower/internal/event"
	"tractionpower/internal/unit"
)

func TestStaleEventDoesNotOverrideNewState(t *testing.T) {
	bus := event.NewBus()
	u := unit.NewUnit("U01", 250, bus)
	u.ApplyEvent(event.Event{Kind: event.KindUnitState, UnitID: "U01", Seq: 10, Payload: map[string]string{"state": "running"}})
	u.ApplyEvent(event.Event{Kind: event.KindUnitState, UnitID: "U01", Seq: 5, Payload: map[string]string{"state": "stopping"}})
	if u.State() != unit.UnitRunning {
		t.Fatalf("stale event overrode newer state: %v", u.State())
	}
}
