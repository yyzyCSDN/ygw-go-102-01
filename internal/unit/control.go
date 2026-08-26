package unit

import (
	"context"
	"errors"
	"fmt"
	"time"

	"tractionpower/internal/dc"
)

type LoadTracker interface {
	Track(unitID string, load float64) (float64, error)
	Release(unitID string, load float64) (float64, error)
}

type RecordWriter interface {
	Append(kind string, unitID string, detail string) error
}

func (u *Unit) Start(ctx context.Context, mon *dc.Monitor, tracker LoadTracker, writer RecordWriter) error {
	u.mu.Lock()
	if u.state != UnitOff {
		u.mu.Unlock()
		return ErrUnitBusy
	}
	u.state = UnitStarting
	u.lastErr = ""
	u.mu.Unlock()
	u.publish(UnitStarting, "start-request")
	if err := u.startSequence(ctx, mon, tracker, writer); err != nil {
		u.failStart(err)
		return err
	}
	u.finishStart()
	return nil
}

// failStart rolls back a failed start: the unit never came up, so it must read
// as off (not running) and remain available for a fresh dispatch. Mirrors failStop.
func (u *Unit) failStart(err error) {
	u.mu.Lock()
	u.state = UnitOff
	u.lastErr = err.Error()
	u.mu.Unlock()
	u.publish(UnitOff, "start-failed")
}

func (u *Unit) finishStart() {
	u.mu.Lock()
	u.state = UnitRunning
	u.startedAt = time.Now()
	u.mu.Unlock()
	u.publish(UnitRunning, "start-complete")
}

func (u *Unit) startSequence(ctx context.Context, mon *dc.Monitor, tracker LoadTracker, writer RecordWriter) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	if mon == nil {
		return errors.New("missing dc monitor")
	}
	ms := mon.Snapshot()
	if ms.State == dc.VoltageOver || ms.State == dc.VoltageLow {
		return fmt.Errorf("%w: bus voltage %s", ErrStartRejected, ms.State)
	}
	total, err := tracker.Track(u.ID(), u.ratedLoad)
	if err != nil {
		return err
	}
	detail := fmt.Sprintf("unit=%s rated=%.1f total=%.1f", u.ID(), u.ratedLoad, total)
	if err := writer.Append("unit-start", u.ID(), detail); err != nil {
		return err
	}
	return nil
}

func (u *Unit) Stop(ctx context.Context, tracker LoadTracker, writer RecordWriter) error {
	u.mu.Lock()
	if u.state != UnitRunning {
		u.mu.Unlock()
		return ErrUnitNotRunning
	}
	u.state = UnitStopping
	u.lastErr = ""
	u.mu.Unlock()
	u.publish(UnitStopping, "stop-request")
	if err := u.stopSequence(ctx, tracker, writer); err != nil {
		u.failStop(err)
		return err
	}
	u.completeStop()
	return nil
}

func (u *Unit) stopSequence(ctx context.Context, tracker LoadTracker, writer RecordWriter) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	total, err := tracker.Release(u.ID(), u.ratedLoad)
	if err != nil {
		return err
	}
	detail := fmt.Sprintf("unit=%s released=%.1f total=%.1f", u.ID(), u.ratedLoad, total)
	if err := writer.Append("unit-stop", u.ID(), detail); err != nil {
		return err
	}
	return nil
}
