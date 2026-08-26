package dc

import (
	"context"
	"testing"
	"time"

	"tractionpower/internal/event"
)

func TestClassifyVoltage(t *testing.T) {
	thresholds := Thresholds{Over: 1800, Under: 900}
	cases := []struct {
		voltage float64
		want    VoltageState
	}{
		{1000, VoltageNormal},
		{1800, VoltageOver},
		{2000, VoltageOver},
		{900, VoltageLow},
		{500, VoltageLow},
	}
	for _, tc := range cases {
		if got := ClassifyVoltage(tc.voltage, thresholds); got != tc.want {
			t.Fatalf("classify %v = %v, want %v", tc.voltage, got, tc.want)
		}
	}
}

func TestMonitorSampleHistoryAndTripHook(t *testing.T) {
	bus := event.NewBus()
	mon := NewMonitor("U01-DC", Thresholds{Over: 1800, Under: 900}, bus)
	tripped := false
	mon.SetTripHook(func(ms Measurement) {
		if ms.State == VoltageOver {
			tripped = true
		}
	})
	mon.Sample(1000)
	mon.Sample(2000)
	if mon.State() != VoltageOver {
		t.Fatalf("state = %v, want overvoltage", mon.State())
	}
	if mon.Voltage() != 2000 {
		t.Fatalf("voltage = %v, want 2000", mon.Voltage())
	}
	if mon.LastSeq() != 2 {
		t.Fatalf("seq = %d, want 2", mon.LastSeq())
	}
	if len(mon.History()) != 2 {
		t.Fatalf("history length = %d, want 2", len(mon.History()))
	}
	if !tripped {
		t.Fatal("trip hook was not invoked on overvoltage")
	}
	snapshot := mon.Snapshot()
	if snapshot.State != VoltageOver {
		t.Fatalf("snapshot state = %v", snapshot.State)
	}
}

func TestBreakerOpenCloseAndConfirm(t *testing.T) {
	bus := event.NewBus()
	breaker := NewBreaker("U01-BRK", bus)
	ctx := context.Background()
	if confirmed, _ := breaker.ConfirmOpen(ctx, time.Second); confirmed {
		t.Fatal("breaker reported open while closed")
	}
	if err := breaker.Open(); err != nil {
		t.Fatalf("open: %v", err)
	}
	if confirmed, _ := breaker.ConfirmOpen(ctx, time.Second); !confirmed {
		t.Fatal("breaker did not confirm open position")
	}
	if err := breaker.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	if confirmed, _ := breaker.ConfirmClose(ctx, time.Second); !confirmed {
		t.Fatal("breaker did not confirm closed position")
	}
	if breaker.Operations() != 2 {
		t.Fatalf("operations = %d, want 2", breaker.Operations())
	}
	if err := breaker.Close(); err == nil {
		t.Fatal("second close should fail")
	}
}

func TestFleetRegisterAndLookup(t *testing.T) {
	bus := event.NewBus()
	fleet := NewFleet()
	mon := NewMonitor("U02-DC", Thresholds{Over: 1800, Under: 900}, bus)
	if err := fleet.Register(mon); err != nil {
		t.Fatalf("register: %v", err)
	}
	if err := fleet.Register(mon); err == nil {
		t.Fatal("duplicate register should fail")
	}
	if fleet.Get("U02-DC") != mon {
		t.Fatal("lookup failed")
	}
	if fleet.Count() != 1 {
		t.Fatalf("count = %d, want 1", fleet.Count())
	}
}

func TestTrackerObserveStats(t *testing.T) {
	tracker := NewTracker()
	tracker.Observe(Sample{ID: "U01-DC", Voltage: 1000, State: VoltageNormal, Seq: 1})
	tracker.Observe(Sample{ID: "U01-DC", Voltage: 2000, State: VoltageOver, Seq: 2})
	stats := tracker.Stats()
	if stats.Samples != 2 || stats.OverCount != 1 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
	if stats.Peak != 2000 || stats.Minimum != 1000 {
		t.Fatalf("unexpected peak/min: %+v", stats)
	}
}
