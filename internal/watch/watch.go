// Package watch watches the directory, not the inode, so atomic save replacement works.
package watch

import (
	"context"
	"d2grail/internal/config"
	"fmt"
	"github.com/fsnotify/fsnotify"
	"path/filepath"
	"strings"
	"time"
)

func Run(ctx context.Context, c config.Config, scan func() error) error {
	if e := c.Validate(); e != nil {
		return e
	}
	if c.Scope != "shared" {
		return fmt.Errorf("watch supports shared scope only")
	}
	w, e := fsnotify.NewWatcher()
	if e != nil {
		return e
	}
	defer w.Close()
	if e = w.Add(c.SaveDir); e != nil {
		return e
	}
	delay := time.Duration(c.DebounceMS) * time.Millisecond
	timer := time.NewTimer(time.Hour)
	timer.Stop()
	defer timer.Stop()
	var tick <-chan time.Time
	schedule := func() {
		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}
		timer.Reset(delay)
		tick = timer.C
	}
	if scan() != nil {
		schedule()
	}
	for {
		select {
		case <-ctx.Done():
			return nil
		case event, ok := <-w.Events:
			if !ok {
				return fmt.Errorf("filesystem watcher closed")
			}
			if strings.EqualFold(filepath.Base(event.Name), c.StashName()) && event.Op&(fsnotify.Create|fsnotify.Write|fsnotify.Rename|fsnotify.Remove) != 0 {
				schedule()
			}
		case e, ok := <-w.Errors:
			if !ok {
				return fmt.Errorf("filesystem watcher closed")
			}
			return fmt.Errorf("filesystem watch: %w", e)
		case <-tick:
			tick = nil
			if scan() != nil {
				schedule()
			}
		}
	}
}
