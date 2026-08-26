package record

import (
	"testing"

	"tractionpower/internal/event"
)

func TestRecordHandleReleasedAfterWrite(t *testing.T) {
	r := NewRecorder(t.TempDir(), event.NewBus())
	t.Cleanup(func() { _ = r.Close() })
	for i := 0; i < 5; i++ {
		if err := r.Append("unit-start", "U01", "detail"); err != nil {
			t.Fatalf("append %d: %v", i, err)
		}
	}
	if r.active != 0 {
		t.Fatalf("active handles after writes = %d, want 0", r.active)
	}
	if r.openFile != nil {
		t.Fatal("telemetry file handle must be released after each write")
	}
}
