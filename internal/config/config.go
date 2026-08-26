package config

import (
	"flag"
	"fmt"
	"time"
)

type Config struct {
	Addr          string
	DataDir       string
	TripTimeout   time.Duration
	RestoreWindow time.Duration
	Overvoltage   float64
	Undervoltage  float64
	HistoryCap    int
	RecordCap     int
}

func Default() Config {
	return Config{
		Addr:          "127.0.0.1:8090",
		DataDir:       "./data",
		TripTimeout:   6 * time.Second,
		RestoreWindow: 30 * time.Second,
		Overvoltage:   1800,
		Undervoltage:  900,
		HistoryCap:    512,
		RecordCap:     10000,
	}
}

func (c Config) WithFlags(addr string, dir string) Config {
	if addr != "" {
		c.Addr = addr
	}
	if dir != "" {
		c.DataDir = dir
	}
	return c
}

func (c Config) Validate() error {
	if c.TripTimeout <= 0 {
		return fmt.Errorf("trip timeout must be positive")
	}
	if c.RestoreWindow <= 0 {
		return fmt.Errorf("restore window must be positive")
	}
	if c.Overvoltage <= c.Undervoltage {
		return fmt.Errorf("overvoltage threshold must exceed undervoltage threshold")
	}
	if c.HistoryCap < 16 {
		return fmt.Errorf("history capacity is too small")
	}
	return nil
}

func BindFlags(fs *flag.FlagSet) (*string, *string) {
	addr := fs.String("addr", "", "listen address")
	dir := fs.String("dir", "", "data directory")
	return addr, dir
}
