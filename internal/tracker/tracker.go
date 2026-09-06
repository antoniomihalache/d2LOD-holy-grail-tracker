package tracker

import (
	"crypto/sha256"
	"d2grail/internal/config"
	"d2grail/internal/d2"
	"d2grail/internal/grail"
	"d2grail/internal/plugy"
	"d2grail/internal/state"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type Result struct {
	Pages    int                       `json:"pages"`
	Items    []d2.Item                 `json:"items"`
	Found    map[string]bool           `json:"found"`
	Progress map[string]grail.Progress `json:"progress"`
	Warnings []string                  `json:"warnings,omitempty"`
}

func ReadFile(path string) (*plugy.Stash, error) {
	f, e := os.Open(path)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	before, e := f.Stat()
	if e != nil {
		return nil, e
	}
	if !before.Mode().IsRegular() {
		return nil, fmt.Errorf("not a regular file")
	}
	b, e := io.ReadAll(io.LimitReader(f, plugy.MaxBytes+1))
	if e != nil {
		return nil, e
	}
	after, e := f.Stat()
	if e != nil {
		return nil, e
	}
	if before.Size() != after.Size() || !before.ModTime().Equal(after.ModTime()) {
		return nil, fmt.Errorf("save changed during read; retry")
	}
	return plugy.Parse(b)
}
func Scan(c config.Config) (Result, error) {
	var out Result
	if e := c.Validate(); e != nil {
		return out, e
	}
	// All-save mode is explicit about incomplete support: never silently omit characters.
	if c.Scope == "all" {
		return out, fmt.Errorf("all-save scope is not implemented: .d2s and personal .d2x parsing require a later milestone; use scope=shared")
	}
	path := filepath.Join(c.SaveDir, c.StashName())
	absSave, _ := filepath.Abs(path)
	absState, _ := filepath.Abs(c.StateFile)
	ext := strings.ToLower(filepath.Ext(c.StateFile))
	if strings.EqualFold(absSave, absState) || ext == ".sss" || ext == ".d2s" || ext == ".d2x" {
		return out, fmt.Errorf("state_file must not be a game save")
	}
	stash, e := ReadFile(path)
	if e != nil {
		return out, e
	}
	cat, e := grail.Load(c.Version)
	if e != nil {
		return out, e
	}
	for _, p := range stash.Pages {
		out.Pages++
		out.Items = append(out.Items, p.Items...)
	}
	cat.Label(out.Items)
	found := cat.Found(out.Items)
	unlock, e := state.Lock(c.StateFile)
	if e != nil {
		return out, e
	}
	defer unlock()
	s, e := state.Load(c.StateFile)
	if e != nil {
		return out, fmt.Errorf("load history: %w", e)
	}
	dir, e := filepath.Abs(c.SaveDir)
	if e != nil {
		return out, e
	}
	if real, e := filepath.EvalSymlinks(dir); e == nil {
		dir = real
	}
	key := fmt.Sprintf("%s/%s/%s/%x", c.Version, c.Mode, c.Scope, sha256.Sum256([]byte(filepath.Clean(dir))))
	p := s.Update(key, found)
	if e = s.Save(c.StateFile); e != nil {
		return out, fmt.Errorf("save history: %w", e)
	}
	out.Found = p.Owned
	if c.Tracking == "ever-found" {
		out.Found = p.Ever
	}
	out.Found = cat.Tracked(out.Found)
	out.Progress = cat.Progress(out.Found)
	return out, nil
}
