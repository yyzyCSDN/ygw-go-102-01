package record

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func (r *Recorder) openOrReuse() (*os.File, error) {
	if r.openFile != nil {
		return r.openFile, nil
	}
	path := filepath.Join(r.dir, "telemetry.log")
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, err
	}
	r.openFile = f
	return f, nil
}

func (r *Recorder) Rotate() error {
	r.mu.Lock()
	if r.openFile != nil {
		if err := r.openFile.Close(); err != nil {
			r.mu.Unlock()
			return err
		}
		r.openFile = nil
	}
	old := filepath.Join(r.dir, "telemetry.log")
	next := filepath.Join(r.dir, fmt.Sprintf("telemetry-%d.log", time.Now().UnixNano()))
	err := os.Rename(old, next)
	r.mu.Unlock()
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func (r *Recorder) SaveProtectSnapshot(states map[string]string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	path := filepath.Join(r.dir, "protect-snapshot.json")
	payload, err := json.Marshal(states)
	if err != nil {
		return err
	}
	return os.WriteFile(path, payload, 0o644)
}

func (r *Recorder) LoadProtectSnapshot() (map[string]string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	path := filepath.Join(r.dir, "protect-snapshot.json")
	payload, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	states := make(map[string]string)
	if err := json.Unmarshal(payload, &states); err != nil {
		return nil, err
	}
	return states, nil
}

func (r *Recorder) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.openFile == nil {
		return nil
	}
	err := r.openFile.Close()
	r.openFile = nil
	return err
}
