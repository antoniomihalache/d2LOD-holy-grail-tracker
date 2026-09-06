package watch

import (
	"context"
	"d2grail/internal/config"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDebounceAndReplacement(t *testing.T) {
	c := config.Default()
	c.SaveDir = t.TempDir()
	c.DebounceMS = 150
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := make(chan struct{}, 20)
	done := make(chan error, 1)
	go func() { done <- Run(ctx, c, func() error { calls <- struct{}{}; return nil }) }()
	wait := func() {
		t.Helper()
		select {
		case <-calls:
		case <-time.After(3 * time.Second):
			t.Fatal("no scan")
		}
	}
	wait()
	path := filepath.Join(c.SaveDir, c.StashName())
	for i := 0; i < 3; i++ {
		if e := os.WriteFile(path, []byte{byte(i)}, 0600); e != nil {
			t.Fatal(e)
		}
		time.Sleep(25 * time.Millisecond)
	}
	wait()
	select {
	case <-calls:
		t.Fatal("burst was not debounced")
	case <-time.After(250 * time.Millisecond):
	}
	os.WriteFile(filepath.Join(c.SaveDir, "ignored.txt"), []byte("x"), 0600)
	select {
	case <-calls:
		t.Fatal("unrelated file triggered scan")
	case <-time.After(250 * time.Millisecond):
	}
	os.Remove(path)
	os.WriteFile(path, []byte("replacement"), 0600)
	wait()
	cancel()
	select {
	case e := <-done:
		if e != nil {
			t.Fatal(e)
		}
	case <-time.After(time.Second):
		t.Fatal("watcher did not stop")
	}
}
