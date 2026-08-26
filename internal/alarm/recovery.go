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
			p.ApplyState(protect.ProtectTripped)
			restored++
			m.recordSnapshotRestore(u.ID())
			continue
		}
		p.ApplyState(ss)
	}
	return restored
}

func (m *Manager) recordSnapshotRestore(unitID string) {
	m.EvaluateReject(unitID, "restored tripped state from snapshot")
}
