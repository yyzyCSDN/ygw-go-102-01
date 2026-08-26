package dc_test

import (
	"context"
	"testing"

	"tractionpower/internal/dc"
	"tractionpower/internal/event"
	"tractionpower/internal/load"
	"tractionpower/internal/record"
	"tractionpower/internal/unit"
)

func TestUnitStartFailureNotShownAsRunning(t *testing.T) {
	bus := event.NewBus()
	u := unit.NewUnit("U01", 250, bus)
	mon := dc.NewMonitor("U01-DC", dc.Thresholds{Over: 1800, Under: 900}, bus)
	mon.Sample(2000)
	loadSvc := load.New(bus)
	rec := record.NewRecorder(t.TempDir(), bus)
	t.Cleanup(func() { _ = rec.Close() })
	ctx := context.Background()
	if err := u.Start(ctx, mon, loadSvc, rec); err == nil {
		t.Fatal("start on an overvoltage bus must fail")
	}
	if u.State() == unit.UnitRunning {
		t.Fatal("unit must not be shown as running after a failed start")
	}
	mon.Sample(1000)
	if err := u.Start(ctx, mon, loadSvc, rec); err != nil {
		t.Fatalf("retry after failed start must be allowed: %v", err)
	}
	if u.State() != unit.UnitRunning {
		t.Fatalf("state after retry = %v, want running", u.State())
	}
}
