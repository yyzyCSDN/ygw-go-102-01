package load

import "testing"

func TestTrackRelease(t *testing.T) {
	loadSvc := New(nil)
	total, err := loadSvc.Track("U01", 250)
	if err != nil {
		t.Fatalf("track: %v", err)
	}
	if total != 250 {
		t.Fatalf("total = %v, want 250", total)
	}
	if _, err := loadSvc.Track("U02", 500); err != nil {
		t.Fatalf("track second: %v", err)
	}
	if loadSvc.Total() != 750 {
		t.Fatalf("total = %v, want 750", loadSvc.Total())
	}
	if loadSvc.Peak() != 750 {
		t.Fatalf("peak = %v, want 750", loadSvc.Peak())
	}
	if loadSvc.UnitCount() != 2 {
		t.Fatalf("unit count = %d, want 2", loadSvc.UnitCount())
	}
	total, err = loadSvc.Release("U01", 250)
	if err != nil {
		t.Fatalf("release: %v", err)
	}
	if total != 500 {
		t.Fatalf("total after release = %v, want 500", total)
	}
	if loadSvc.ByUnit("U01") != 0 {
		t.Fatalf("U01 load = %v, want 0", loadSvc.ByUnit("U01"))
	}
	if _, err := loadSvc.Track("U01", -1); err == nil {
		t.Fatal("negative load should fail")
	}
}

func TestAllocateAndUtilization(t *testing.T) {
	allocations := Allocate([]AllocUnit{
		{ID: "U01", Rated: 250},
		{ID: "U02", Rated: 500},
	}, 750)
	if len(allocations) != 2 {
		t.Fatalf("allocations = %d, want 2", len(allocations))
	}
	if allocations[0].Share != 250 || allocations[1].Share != 500 {
		t.Fatalf("unexpected shares: %+v", allocations)
	}
	if Utilization(allocations) != 1 {
		t.Fatalf("utilization = %v, want 1", Utilization(allocations))
	}
	if SpareCapacity(allocations, 1000) != 0 {
		t.Fatalf("spare capacity should be 0 when fully loaded")
	}
	empty := Allocate(nil, 0)
	if len(empty) != 0 {
		t.Fatalf("empty allocations should be empty")
	}
}

func TestLoadCallsCounter(t *testing.T) {
	loadSvc := New(nil)
	_, _ = loadSvc.Track("U01", 100)
	_, _ = loadSvc.Release("U01", 100)
	if loadSvc.Calls() != 2 {
		t.Fatalf("calls = %d, want 2", loadSvc.Calls())
	}
}
