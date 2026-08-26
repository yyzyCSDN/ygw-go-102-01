package main

import (
	"context"
	"fmt"
	"os"
	"sort"
	"time"

	"tractionpower/internal/alarm"
	"tractionpower/internal/config"
	"tractionpower/internal/console"
	"tractionpower/internal/dc"
	"tractionpower/internal/event"
	"tractionpower/internal/load"
	"tractionpower/internal/protect"
	"tractionpower/internal/record"
	"tractionpower/internal/unit"
)

type app struct {
	cfg      config.Config
	bus      *event.Bus
	fleet    *dc.Fleet
	loadSvc  *load.Load
	alarms   *alarm.Manager
	records  *record.Recorder
	console  *console.Console
	tracker  *dc.Tracker
	units    map[string]*unit.Unit
	protects map[string]*protect.Protect
	breakers map[string]*dc.Breaker
}

func buildApp(cfg config.Config) (*app, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(cfg.DataDir, 0o755); err != nil {
		return nil, err
	}
	bus := event.NewBus()
	bus.SetCap(cfg.HistoryCap)
	fleet := dc.NewFleet()
	loadSvc := load.New(bus)
	rec := record.NewRecorder(cfg.DataDir, bus)
	mgr := alarm.NewManager("main-alarm", bus)
	mgr.SetCap(1024)
	fanout := alarm.NewFanout()
	mgr.SetDispatcher(fanout)
	con := console.New(fleet, loadSvc, mgr, rec, bus)
	con.SetRestoreWindow(cfg.RestoreWindow)
	fanout.Add(con)
	tracker := dc.NewTracker()

	units := make(map[string]*unit.Unit)
	protects := make(map[string]*protect.Protect)
	breakers := make(map[string]*dc.Breaker)

	for i := 1; i <= 4; i++ {
		id := fmt.Sprintf("U%02d", i)
		u := unit.NewUnit(id, float64(250*i), bus)
		units[id] = u
		con.RegisterUnit(u)
		brk := dc.NewBreaker(id+"-BRK", bus)
		breakers[id] = brk
		mon := dc.NewMonitor(id+"-DC", dc.Thresholds{Over: cfg.Overvoltage, Under: cfg.Undervoltage}, bus)
		if err := fleet.Register(mon); err != nil {
			return nil, err
		}
		mon.SetSampleHook(func(ms dc.Measurement) {
			tracker.Observe(dc.Sample{
				ID:      ms.ID,
				Voltage: ms.Voltage,
				State:   ms.State,
				Seq:     ms.Seq,
				At:      ms.At,
			})
		})
		p := protect.New(id+"-PROT", cfg.TripTimeout, bus)
		protects[id] = p
		con.RegisterProtect(p, id)
		local := u
		breaker := brk
		prot := p
		mon.SetTripHook(func(ms dc.Measurement) {
			ctx, cancel := context.WithTimeout(context.Background(), cfg.TripTimeout)
			defer cancel()
			_ = breaker.Open()
			_ = prot.Trip(ctx, breaker, local, id, "overvoltage")
		})
	}

	bus.Subscribe(event.KindProtect, func(e event.Event) {
		action := e.Payload["action"]
		switch action {
		case "trip-complete":
			mgr.EvaluateTrip(e.UnitID)
		case "reset-complete":
			mgr.EvaluateRestore(e.UnitID)
		case "reset-rejected":
			mgr.EvaluateReject(e.UnitID, "restore rejected: "+e.Payload["reason"])
		}
		saveProtectSnapshot(rec, protects)
	})
	bus.Subscribe(event.KindUnitState, func(e event.Event) {
		if u := units[e.UnitID]; u != nil {
			u.ApplyEvent(e)
		}
	})

	snapshot := loadSnapshot(rec)
	live := func(unitID string) bool {
		p := protects[unitID]
		if p == nil {
			return false
		}
		return p.IsTripped(unitID)
	}
	mgr.Rebuild(snapshot, live, unitList(units), protects)
	con.ReplayEvents(bus.Recent(event.KindUnitState, cfg.HistoryCap))

	return &app{
		cfg:      cfg,
		bus:      bus,
		fleet:    fleet,
		loadSvc:  loadSvc,
		alarms:   mgr,
		records:  rec,
		console:  con,
		tracker:  tracker,
		units:    units,
		protects: protects,
		breakers: breakers,
	}, nil
}

func unitList(units map[string]*unit.Unit) []*unit.Unit {
	ids := make([]string, 0, len(units))
	for id := range units {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	rows := make([]*unit.Unit, 0, len(ids))
	for _, id := range ids {
		rows = append(rows, units[id])
	}
	return rows
}

func loadSnapshot(rec *record.Recorder) map[string]protect.ProtectState {
	raw, err := rec.LoadProtectSnapshot()
	if err != nil {
		return nil
	}
	snapshot := make(map[string]protect.ProtectState)
	for id, state := range raw {
		switch state {
		case protect.ProtectTripped.String():
			snapshot[id] = protect.ProtectTripped
		case protect.ProtectHeld.String():
			snapshot[id] = protect.ProtectHeld
		case protect.ProtectReset.String():
			snapshot[id] = protect.ProtectReset
		default:
			snapshot[id] = protect.ProtectArmed
		}
	}
	return snapshot
}

func saveProtectSnapshot(rec *record.Recorder, protects map[string]*protect.Protect) {
	states := make(map[string]string)
	for id, p := range protects {
		states[id] = p.State().String()
	}
	_ = rec.SaveProtectSnapshot(states)
}

func (a *app) sampleUnit(id string, voltage float64) (dc.Measurement, bool) {
	mon := a.fleet.Get(id + "-DC")
	if mon == nil {
		return dc.Measurement{}, false
	}
	return mon.Sample(voltage), true
}

func (a *app) startUnit(ctx context.Context, id string) error {
	return a.console.StartUnit(ctx, id, a.fleet.Get(id+"-DC"), a.loadSvc, a.records)
}

func (a *app) stopUnit(ctx context.Context, id string) error {
	return a.console.StopUnit(ctx, id, a.loadSvc, a.records)
}

func (a *app) restore(ctx context.Context, cmdID, id string) error {
	p := a.protects[id]
	if p == nil {
		return console.ErrUnknownProtect
	}
	breaker := a.breakers[id]
	u := a.units[id]
	return a.console.Restore(ctx, cmdID, p, breaker, u, id)
}

func (a *app) trip(ctx context.Context, id, reason string) error {
	p := a.protects[id]
	if p == nil {
		return console.ErrUnknownProtect
	}
	breaker := a.breakers[id]
	_ = breaker.Open()
	return a.console.TripProtect(ctx, id, reason, breaker)
}

func (a *app) setLocal(id string, local bool) error {
	return a.console.SetLocal(id, local)
}

func (a *app) runProbe() map[string]string {
	breakerOps := 0
	for _, breaker := range a.breakers {
		breakerOps += breaker.Operations()
	}
	stats := a.tracker.Stats()
	return map[string]string{
		"units":          fmt.Sprintf("%d", len(a.units)),
		"protects":       fmt.Sprintf("%d", len(a.protects)),
		"load":           fmt.Sprintf("%.1f", a.loadSvc.Total()),
		"breaker_ops":    fmt.Sprintf("%d", breakerOps),
		"dc_samples":     fmt.Sprintf("%d", stats.Samples),
		"dc_overvoltage": fmt.Sprintf("%d", stats.OverCount),
		"uptime":         time.Now().Format(time.RFC3339),
	}
}
