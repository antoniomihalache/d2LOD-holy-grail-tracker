package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Config struct {
	Version    string `json:"version"`
	SaveDir    string `json:"save_dir"`
	Mode       string `json:"mode"`
	Scope      string `json:"scope"`
	Tracking   string `json:"tracking"`
	StateFile  string `json:"state_file"`
	DebounceMS int    `json:"debounce_ms"`
}

func Default() Config {
	return Config{"lod-1.14d", ".", "hc", "shared", "ever-found", "state.json", 750}
}
func Load(path string) (Config, error) {
	c := Default()
	b, e := os.ReadFile(path)
	if e != nil {
		return c, e
	}
	if e = json.Unmarshal(b, &c); e != nil {
		return c, e
	}
	if !filepath.IsAbs(c.SaveDir) {
		c.SaveDir = filepath.Join(filepath.Dir(path), c.SaveDir)
	}
	if !filepath.IsAbs(c.StateFile) {
		c.StateFile = filepath.Join(filepath.Dir(path), c.StateFile)
	}
	return c, c.Validate()
}
func (c Config) Validate() error {
	if c.Version != "lod-1.14d" {
		return fmt.Errorf("only lod-1.14d is supported")
	}
	if c.Mode != "hc" && c.Mode != "sc" {
		return fmt.Errorf("mode must be hc or sc")
	}
	if c.Scope != "shared" && c.Scope != "all" {
		return fmt.Errorf("scope must be shared or all")
	}
	if c.Tracking != "owned" && c.Tracking != "ever-found" {
		return fmt.Errorf("tracking must be owned or ever-found")
	}
	if c.DebounceMS < 100 || c.DebounceMS > 60000 {
		return fmt.Errorf("debounce_ms must be 100..60000")
	}
	if c.SaveDir == "" || c.StateFile == "" {
		return fmt.Errorf("save_dir and state_file are required")
	}
	return nil
}
func (c Config) StashName() string {
	if c.Mode == "hc" {
		return "_LOD_HC_SharedStashSave.sss"
	}
	return "_LOD_SharedStashSave.sss"
}
