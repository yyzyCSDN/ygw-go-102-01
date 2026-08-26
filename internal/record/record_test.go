package record

import (
	"testing"

	"tractionpower/internal/event"
)

func TestAppendAndFingerprint(t *testing.T) {
	bus := event.NewBus()
	r := NewRecorder(t.TempDir(), bus)
	t.Cleanup(func() { _ = r.Close() })
	if err := r.Append("unit-start", "U01", "unit=U01 rated=250"); err != nil {
		t.Fatalf("append: %v", err)
	}
	if r.Entries() != 1 {
		t.Fatalf("entries = %d, want 1", r.Entries())
	}
	if r.LastFingerprint() == "" {
		t.Fatal("fingerprint is empty")
	}
	latest := r.Latest()
	if latest == nil || latest.Seq != 1 || latest.Kind != "unit-start" {
		t.Fatalf("latest = %+v", latest)
	}
	if latest.Fingerprint != r.LastFingerprint() {
		t.Fatal("fingerprint mismatch")
	}
}

func TestFingerprintStable(t *testing.T) {
	if Fingerprint([]byte("abc")) != Fingerprint([]byte("abc")) {
		t.Fatal("fingerprint is not stable")
	}
	if Fingerprint([]byte("abc")) == Fingerprint([]byte("abd")) {
		t.Fatal("fingerprint collision on distinct input")
	}
}

func TestRecorderRotate(t *testing.T) {
	dir := t.TempDir()
	r := NewRecorder(dir, nil)
	t.Cleanup(func() { _ = r.Close() })
	if err := r.Append("unit-start", "U01", "x"); err != nil {
		t.Fatalf("append: %v", err)
	}
	if err := r.Rotate(); err != nil {
		t.Fatalf("rotate: %v", err)
	}
	if err := r.Append("unit-stop", "U01", "y"); err != nil {
		t.Fatalf("append after rotate: %v", err)
	}
	if r.Entries() != 2 {
		t.Fatalf("entries = %d, want 2", r.Entries())
	}
}

func TestSnapshotRoundTrip(t *testing.T) {
	dir := t.TempDir()
	r := NewRecorder(dir, nil)
	if err := r.SaveProtectSnapshot(map[string]string{"U01": "tripped"}); err != nil {
		t.Fatalf("save: %v", err)
	}
	states, err := r.LoadProtectSnapshot()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if states["U01"] != "tripped" {
		t.Fatalf("states = %+v", states)
	}
}

func TestActiveHandlesAfterAppend(t *testing.T) {
	dir := t.TempDir()
	r := NewRecorder(dir, nil)
	t.Cleanup(func() { _ = r.Close() })
	if err := r.Append("unit-start", "U01", "x"); err != nil {
		t.Fatalf("append: %v", err)
	}
	if r.Active() > 1 {
		t.Fatalf("active handles = %d, want at most 1", r.Active())
	}
}
