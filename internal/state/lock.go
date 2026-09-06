package state

import (
	"fmt"
	"os"
	"path/filepath"
)

// Lock prevents cooperating CLI/UI instances from overwriting each other's history.
// A crashed writer leaves a lock file, which must be removed after confirming no writer runs.
func Lock(path string) (func(), error) {
	if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		return nil, e
	}
	f, e := os.OpenFile(path+".lock", os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return nil, fmt.Errorf("history is locked or inaccessible (%s.lock): %w", path, e)
	}
	if _, e = fmt.Fprintf(f, "pid=%d\n", os.Getpid()); e != nil {
		f.Close()
		os.Remove(path + ".lock")
		return nil, e
	}
	if e = f.Close(); e != nil {
		os.Remove(path + ".lock")
		return nil, e
	}
	return func() { os.Remove(path + ".lock") }, nil
}
