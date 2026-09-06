package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfig(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "config.json")
	os.WriteFile(p, []byte(`{"save_dir":"saves","state_file":"history.json"}`), 0600)
	c, e := Load(p)
	if e != nil {
		t.Fatal(e)
	}
	if c.SaveDir != filepath.Join(d, "saves") || c.StateFile != filepath.Join(d, "history.json") {
		t.Fatal(c)
	}
	for _, mutate := range []func(*Config){func(c *Config) { c.Mode = "bad" }, func(c *Config) { c.Version = "d2r" }, func(c *Config) { c.DebounceMS = 0 }, func(c *Config) { c.Scope = "bad" }, func(c *Config) { c.Tracking = "bad" }} {
		x := Default()
		mutate(&x)
		if x.Validate() == nil {
			t.Fatal(x)
		}
	}
}
