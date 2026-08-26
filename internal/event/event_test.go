package event

import "testing"

func TestBusPublishSubscribeHistory(t *testing.T) {
	bus := NewBus()
	var got []Event
	unsub := bus.Subscribe(KindMeasurement, func(e Event) {
		got = append(got, e)
	})
	defer unsub()
	bus.Publish(Event{Kind: KindMeasurement, UnitID: "A"})
	bus.Publish(Event{Kind: KindMeasurement, UnitID: "B"})
	if len(got) != 2 {
		t.Fatalf("expected 2 deliveries, got %d", len(got))
	}
	rows := bus.History(KindMeasurement, 0)
	if len(rows) != 2 {
		t.Fatalf("expected 2 history rows, got %d", len(rows))
	}
	bus.Publish(Event{Kind: KindUnitState, UnitID: "C"})
	if bus.Count(KindMeasurement) != 2 {
		t.Fatalf("expected 2 measurement events, got %d", bus.Count(KindMeasurement))
	}
	recent := bus.Recent(KindMeasurement, 1)
	if len(recent) != 1 || recent[0].UnitID != "B" {
		t.Fatalf("unexpected recent rows: %+v", recent)
	}
}

func TestBusUnsubscribeStopsDelivery(t *testing.T) {
	bus := NewBus()
	count := 0
	unsub := bus.Subscribe(KindAlert, func(e Event) {
		count++
	})
	bus.Publish(Event{Kind: KindAlert})
	unsub()
	bus.Publish(Event{Kind: KindAlert})
	if count != 1 {
		t.Fatalf("expected 1 delivery after unsubscribe, got %d", count)
	}
}

func TestBusCapacityTrimsHistory(t *testing.T) {
	bus := NewBus()
	bus.SetCap(32)
	for i := 0; i < 100; i++ {
		bus.Publish(Event{Kind: KindTelemetry, UnitID: "U"})
	}
	if bus.Capacity() != 32 {
		t.Fatalf("capacity changed unexpectedly: %d", bus.Capacity())
	}
	if bus.Count(KindTelemetry) > 32 {
		t.Fatalf("history not trimmed: %d", bus.Count(KindTelemetry))
	}
	if bus.LatestSeq() != 100 {
		t.Fatalf("latest seq should be 100, got %d", bus.LatestSeq())
	}
}
