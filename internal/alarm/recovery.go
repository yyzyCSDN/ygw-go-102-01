package alarm

import (
	"tractionpower/internal/protect"
	"tractionpower/internal/unit"
)

func (m *Manager) Rebuild(snapshot map[string]protect.ProtectState, live func(string) bool, units []*unit.Unit, targets map[string]*protect.Protect) int {
	restored := 0
	for _, u := range units {
		p := targets[u.ID()]
		if p == nil {
			continue
		}
		ss, ok := snapshot[u.ID()]
		if !ok {
			p.ApplyState(protect.ProtectArmed)
			continue
		}
		if ss == protect.ProtectTripped {
			restored += m.applyLiveState(p, u.ID(), live)
			continue
		}
		p.ApplyState(ss)
	}
	return restored
}

func (m *Manager) applyLiveState(p *protect.Protect, unitID string, live func(string) bool) int {
	if live(unitID) {
		p.ApplyState(protect.ProtectTripped)
		m.recordLiveTripped(unitID)
		return 0
	}
	p.ApplyState(protect.ProtectArmed)
	m.recordRestored(unitID)
	return 1
}

func (m *Manager) recordLiveTripped(unitID string) {
	m.EvaluateTrip(unitID)
}
