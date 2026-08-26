package alarm

func (m *Manager) EvaluateTrip(unitID string) Alert {
	return m.Evaluate("trip", unitID, "critical", "protection tripped")
}

func (m *Manager) EvaluateRestore(unitID string) Alert {
	return m.Evaluate("restore", unitID, "info", "protection restored")
}

func (m *Manager) EvaluateReject(unitID, detail string) Alert {
	return m.Evaluate("reject", unitID, "warning", detail)
}

func (m *Manager) recordRestored(unitID string) {
	m.EvaluateRestore(unitID)
}
