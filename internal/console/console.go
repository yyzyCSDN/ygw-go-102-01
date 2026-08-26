package console

import (
	"sync"
	"time"

	"tractionpower/internal/alarm"
	"tractionpower/internal/dc"
	"tractionpower/internal/event"
	"tractionpower/internal/load"
	"tractionpower/internal/protect"
	"tractionpower/internal/record"
	"tractionpower/internal/unit"
)

type Console struct {
	fleet         *dc.Fleet
	loadSvc       *load.Load
	alarms        *alarm.Manager
	records       *record.Recorder
	bus           *event.Bus
	restoreWindow time.Duration
	mu            sync.Mutex
	units         map[string]*unit.Unit
	protects      map[string]*protect.Protect
	alerts        []alarm.Alert
	commands      int
	restores      int
	restoreSeen   map[string]time.Time
}

func New(fleet *dc.Fleet, loadSvc *load.Load, alarms *alarm.Manager, records *record.Recorder, bus *event.Bus) *Console {
	return &Console{
		fleet:         fleet,
		loadSvc:       loadSvc,
		alarms:        alarms,
		records:       records,
		bus:           bus,
		restoreWindow: 30 * time.Second,
		units:         make(map[string]*unit.Unit),
		protects:      make(map[string]*protect.Protect),
		alerts:        make([]alarm.Alert, 0, 32),
		restoreSeen:   make(map[string]time.Time),
	}
}

func (c *Console) SetRestoreWindow(d time.Duration) {
	if d <= 0 {
		return
	}
	c.mu.Lock()
	c.restoreWindow = d
	c.mu.Unlock()
}

func (c *Console) RegisterUnit(u *unit.Unit) {
	c.mu.Lock()
	c.units[u.ID()] = u
	c.mu.Unlock()
}

func (c *Console) RegisterProtect(p *protect.Protect, unitID string) {
	c.mu.Lock()
	c.protects[unitID] = p
	c.mu.Unlock()
}

func (c *Console) Unit(id string) *unit.Unit {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.units[id]
}

func (c *Console) Protect(id string) *protect.Protect {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.protects[id]
}

func (c *Console) Commands() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.commands
}

func (c *Console) Restores() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.restores
}

func (c *Console) PendingRestores() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.restoreSeen)
}

func (c *Console) Dispatch(alert alarm.Alert) {
	c.mu.Lock()
	c.alerts = append(c.alerts, alert)
	if len(c.alerts) > 128 {
		c.alerts = c.alerts[len(c.alerts)-128:]
	}
	c.mu.Unlock()
}

func (c *Console) executeRestore(cmdID string, at time.Time) {
	c.restoreSeen[cmdID] = at
	c.restores++
	c.commands++
}

func (c *Console) deduplicatedRestore(cmdID string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()
	c.pruneRestores(now)
	if _, exists := c.restoreSeen[cmdID]; exists {
		return false
	}
	c.executeRestore(cmdID, now)
	return true
}

func (c *Console) Alerts() []alarm.Alert {
	c.mu.Lock()
	defer c.mu.Unlock()
	rows := make([]alarm.Alert, len(c.alerts))
	copy(rows, c.alerts)
	return rows
}
