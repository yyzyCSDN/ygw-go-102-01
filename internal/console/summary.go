package console

import (
	"sort"
	"time"

	"tractionpower/internal/event"
	"tractionpower/internal/load"
)

type UnitView struct {
	ID             string
	State          string
	Local          bool
	LastError      string
	Load           float64
	StartedAt      string
	RunningSeconds int
	LastEventSeq   int64
}

type BusView struct {
	ID      string
	Voltage float64
	State   string
	Seq     int64
}

type ProtectView struct {
	ID      string
	UnitID  string
	State   string
	Reason  string
	Tripped bool
}

type Summary struct {
	Units           []UnitView
	Buses           []BusView
	Protects        []ProtectView
	TotalLoad       float64
	PeakLoad        float64
	Utilization     float64
	SpareCapacity   float64
	Alerts          int
	Records         int
	Commands        int
	Restores        int
	PendingRestores int
	BusEvents       int
	LoadUnits       int
	LoadCalls       int
	TrippedUnits    int
}

func (c *Console) Summary() Summary {
	c.mu.Lock()
	units := make([]*UnitView, 0, len(c.units))
	for _, u := range c.units {
		started := u.StartedAt()
		startedText := ""
		if !started.IsZero() {
			startedText = started.Format(time.RFC3339)
		}
		units = append(units, &UnitView{
			ID:             u.ID(),
			State:          u.State().String(),
			Local:          u.LocalMode(),
			LastError:      u.LastError(),
			Load:           c.loadSvc.ByUnit(u.ID()),
			StartedAt:      startedText,
			RunningSeconds: int(u.RunningFor().Seconds()),
			LastEventSeq:   u.LastEventSeq(),
		})
	}
	buses := make([]*BusView, 0, len(c.units))
	for _, m := range c.fleet.All() {
		buses = append(buses, &BusView{
			ID:      m.ID(),
			Voltage: m.Voltage(),
			State:   m.State().String(),
			Seq:     m.LastSeq(),
		})
	}
	protects := make([]*ProtectView, 0, len(c.protects))
	for unitID, p := range c.protects {
		protects = append(protects, &ProtectView{
			ID:      p.ID(),
			UnitID:  unitID,
			State:   p.State().String(),
			Reason:  p.LastReason(),
			Tripped: p.IsTripped(unitID),
		})
	}
	sort.Slice(units, func(i, j int) bool { return units[i].ID < units[j].ID })
	sort.Slice(buses, func(i, j int) bool { return buses[i].ID < buses[j].ID })
	sort.Slice(protects, func(i, j int) bool { return protects[i].UnitID < protects[j].UnitID })
	totalLoad := c.loadSvc.Total()
	allocUnits := make([]load.AllocUnit, 0, len(units))
	for _, view := range units {
		u := c.units[view.ID]
		allocUnits = append(allocUnits, load.AllocUnit{ID: view.ID, Rated: u.RatedLoad()})
	}
	allocations := load.Allocate(allocUnits, totalLoad)
	utilization := load.Utilization(allocations)
	spare := load.SpareCapacity(allocations, 1000)
	records := 0
	if c.records != nil {
		records = c.records.Entries()
	}
	busEvents := 0
	if c.bus != nil {
		busEvents = c.bus.Count(event.KindMeasurement)
	}
	trippedUnits := 0
	for _, p := range c.protects {
		trippedUnits += p.TripCount()
	}
	summary := Summary{
		TotalLoad:       totalLoad,
		PeakLoad:        c.loadSvc.Peak(),
		Utilization:     utilization,
		SpareCapacity:   spare,
		Alerts:          len(c.alerts),
		Records:         records,
		Commands:        c.commands,
		Restores:        c.restores,
		PendingRestores: len(c.restoreSeen),
		BusEvents:       busEvents,
		LoadUnits:       c.loadSvc.UnitCount(),
		LoadCalls:       c.loadSvc.Calls(),
		TrippedUnits:    trippedUnits,
	}
	for _, view := range units {
		summary.Units = append(summary.Units, *view)
	}
	for _, view := range buses {
		summary.Buses = append(summary.Buses, *view)
	}
	for _, view := range protects {
		summary.Protects = append(summary.Protects, *view)
	}
	c.mu.Unlock()
	return summary
}
