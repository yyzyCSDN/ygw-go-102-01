package console

import (
	"context"
	"errors"
	"testing"
	"time"

	"tractionpower/internal/alarm"
	"tractionpower/internal/dc"
	"tractionpower/internal/event"
	"tractionpower/internal/load"
	"tractionpower/internal/protect"
	"tractionpower/internal/record"
	"tractionpower/internal/unit"
)

func buildConsole(t *testing.T) *Console {
	bus := event.NewBus()
	fleet := dc.NewFleet()
	loadSvc := load.New(bus)
	mgr := alarm.NewManager("m", bus)
	rec := record.NewRecorder(t.TempDir(), bus)
	t.Cleanup(func() { _ = rec.Close() })
	return New(fleet, loadSvc, mgr, rec, bus)
}

func TestSummaryShape(t *testing.T) {
	c := buildConsole(t)
	bus := c.bus
	u := unit.NewUnit("U01", 250, bus)
	mon := dc.NewMonitor("U01-DC", dc.Thresholds{Over: 1800, Under: 900}, bus)
	_ = c.fleet.Register(mon)
	p := protect.New("U01-PROT", time.Second, bus)
	c.RegisterUnit(u)
	c.RegisterProtect(p, "U01")
	summary := c.Summary()
	if len(summary.Units) != 1 || len(summary.Buses) != 1 || len(summary.Protects) != 1 {
		t.Fatalf("summary shapes wrong: %+v", summary)
	}
	if summary.Units[0].ID != "U01" {
		t.Fatalf("unit id = %q", summary.Units[0].ID)
	}
}

func TestRestoreUniqueCommands(t *testing.T) {
	c := buildConsole(t)
	bus := c.bus
	u := unit.NewUnit("U02", 250, bus)
	u.ApplyEvent(event.Event{Kind: event.KindUnitState, UnitID: "U02", Seq: 1, Payload: map[string]string{"state": "running"}})
	p := protect.New("U02-PROT", time.Second, bus)
	breaker := dc.NewBreaker("U02-BRK", bus)
	c.RegisterUnit(u)
	c.RegisterProtect(p, "U02")
	p.ApplyState(protect.ProtectTripped)
	if err := breaker.Open(); err != nil {
		t.Fatalf("open: %v", err)
	}
	ctx := context.Background()
	if err := c.Restore(ctx, "cmd-1", p, breaker, u, "U02"); err != nil {
		t.Fatalf("restore 1: %v", err)
	}
	p.ApplyState(protect.ProtectTripped)
	if err := breaker.Open(); err != nil {
		t.Fatalf("reopen: %v", err)
	}
	if err := c.Restore(ctx, "cmd-2", p, breaker, u, "U02"); err != nil {
		t.Fatalf("restore 2: %v", err)
	}
	if c.Summary().Restores != 2 {
		t.Fatalf("restores = %d, want 2", c.Summary().Restores)
	}
	if c.Summary().PendingRestores != 2 {
		t.Fatalf("pending restores = %d, want 2", c.Summary().PendingRestores)
	}
}

func TestRestoreDuplicateCommandRejected(t *testing.T) {
	c := buildConsole(t)
	bus := c.bus
	u := unit.NewUnit("U05", 250, bus)
	u.ApplyEvent(event.Event{Kind: event.KindUnitState, UnitID: "U05", Seq: 1, Payload: map[string]string{"state": "running"}})
	p := protect.New("U05-PROT", time.Second, bus)
	breaker := dc.NewBreaker("U05-BRK", bus)
	c.RegisterUnit(u)
	c.RegisterProtect(p, "U05")
	p.ApplyState(protect.ProtectTripped)
	if err := breaker.Open(); err != nil {
		t.Fatalf("open: %v", err)
	}
	ctx := context.Background()
	if err := c.Restore(ctx, "dup-1", p, breaker, u, "U05"); err != nil {
		t.Fatalf("restore first: %v", err)
	}
	if breaker.Operations() != 2 {
		t.Fatalf("operations = %d after first restore, want 2", breaker.Operations())
	}
	if c.Summary().Restores != 1 {
		t.Fatalf("restores = %d after first, want 1", c.Summary().Restores)
	}
	// 调度网络抖动：同一条复归指令重发，断路器已处于合位，但保护状态在重发前被重新置为跳闸，
	// 模拟重复指令不应再次触发动作。
	p.ApplyState(protect.ProtectTripped)
	if err := breaker.Open(); err != nil {
		t.Fatalf("reopen: %v", err)
	}
	err := c.Restore(ctx, "dup-1", p, breaker, u, "U05")
	if !errors.Is(err, ErrDuplicateCommand) {
		t.Fatalf("duplicate restore err = %v, want ErrDuplicateCommand", err)
	}
	if c.Summary().Restores != 1 {
		t.Fatalf("restores = %d after duplicate, want 1 (duplicate must not be counted)", c.Summary().Restores)
	}
	if c.Summary().Commands != 1 {
		t.Fatalf("commands = %d after duplicate, want 1", c.Summary().Commands)
	}
}

func TestStartUnitThroughConsole(t *testing.T) {
	c := buildConsole(t)
	u := unit.NewUnit("U03", 250, c.bus)
	mon := dc.NewMonitor("U03-DC", dc.Thresholds{Over: 1800, Under: 900}, c.bus)
	mon.Sample(1000)
	c.RegisterUnit(u)
	if err := c.StartUnit(context.Background(), "U03", mon, c.loadSvc, c.records); err != nil {
		t.Fatalf("start: %v", err)
	}
	if u.State() != unit.UnitRunning {
		t.Fatalf("state = %v", u.State())
	}
	if c.Summary().Commands != 1 {
		t.Fatalf("commands = %d, want 1", c.Summary().Commands)
	}
}

func TestUnknownUnit(t *testing.T) {
	c := buildConsole(t)
	if err := c.StartUnit(context.Background(), "U99", nil, c.loadSvc, c.records); err == nil {
		t.Fatal("unknown unit should fail")
	}
}

func TestReplayEvents(t *testing.T) {
	c := buildConsole(t)
	u := unit.NewUnit("U04", 250, c.bus)
	c.RegisterUnit(u)
	c.ReplayEvents([]event.Event{
		{Kind: event.KindUnitState, UnitID: "U04", Seq: 10, Payload: map[string]string{"state": "running"}},
	})
	if u.State() != unit.UnitRunning {
		t.Fatalf("state = %v, want running", u.State())
	}
}
