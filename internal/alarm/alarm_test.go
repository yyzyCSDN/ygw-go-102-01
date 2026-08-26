package alarm

import "testing"

type sinkFunc func(Alert)

func (f sinkFunc) Dispatch(alert Alert) {
	f(alert)
}

func TestEvaluateAndDispatch(t *testing.T) {
	m := NewManager("m", nil)
	var got []Alert
	m.SetDispatcher(sinkFunc(func(alert Alert) {
		got = append(got, alert)
	}))
	alert := m.Evaluate("overvoltage", "U01", "critical", "bus overvoltage")
	if alert.ID == "" || alert.Seq != 1 {
		t.Fatalf("unexpected alert: %+v", alert)
	}
	if len(got) != 1 {
		t.Fatalf("dispatched = %d, want 1", len(got))
	}
	if m.Count() != 1 {
		t.Fatalf("count = %d, want 1", m.Count())
	}
	latest := m.Latest()
	if latest == nil || latest.Kind != "overvoltage" {
		t.Fatalf("latest = %+v", latest)
	}
}

func TestFanoutDispatch(t *testing.T) {
	fanout := NewFanout()
	count := 0
	fanout.Add(sinkFunc(func(alert Alert) { count++ }))
	fanout.Add(sinkFunc(func(alert Alert) { count++ }))
	fanout.Dispatch(Alert{ID: "a"})
	if count != 2 {
		t.Fatalf("dispatched = %d, want 2", count)
	}
}

func TestManagerCapTrimsAlerts(t *testing.T) {
	m := NewManager("m", nil)
	m.SetCap(16)
	for i := 0; i < 40; i++ {
		m.Evaluate("trip", "U01", "critical", "x")
	}
	if m.Count() != 16 {
		t.Fatalf("count = %d, want 16", m.Count())
	}
}

func TestEvaluateRuleHelpers(t *testing.T) {
	m := NewManager("m", nil)
	trip := m.EvaluateTrip("U01")
	if trip.Level != "critical" {
		t.Fatalf("trip level = %q", trip.Level)
	}
	restore := m.EvaluateRestore("U01")
	if restore.Level != "info" {
		t.Fatalf("restore level = %q", restore.Level)
	}
	reject := m.EvaluateReject("U01", "breaker not open")
	if reject.Level != "warning" {
		t.Fatalf("reject level = %q", reject.Level)
	}
}
