package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	HTTPAddr        string
	Workers         int
	ShutdownTimeout time.Duration
	MaxBodyBytes    int64
}

func Load() Config {
	c := Config{HTTPAddr: ":8080", Workers: 4, ShutdownTimeout: 10 * time.Second, MaxBodyBytes: 32 << 20}
	if v := os.Getenv("GEORASTER_HTTP_ADDR"); v != "" {
		c.HTTPAddr = v
	}
	if v := os.Getenv("GEORASTER_WORKERS"); v != "" {
		if n, e := strconv.Atoi(v); e == nil {
			c.Workers = n
		}
	}
	return c
}
func (c Config) Validate() error {
	if c.Workers < 1 || c.Workers > 64 {
		return fmt.Errorf("workers out of range")
	}
	if c.MaxBodyBytes <= 0 {
		return fmt.Errorf("max body bytes invalid")
	}
	return nil
}
