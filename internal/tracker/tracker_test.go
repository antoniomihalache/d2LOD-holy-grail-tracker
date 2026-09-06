package tracker

import (
	"bytes"
	"d2grail/internal/config"
	"d2grail/internal/testfixture"
	"os"
	"path/filepath"
	"testing"
)

func TestHistoryAndFailure(t *testing.T) {
	c := config.Default()
	c.SaveDir = t.TempDir()
	c.StateFile = filepath.Join(t.TempDir(), "state.json")
	path := filepath.Join(c.SaveDir, c.StashName())
	write := func(b []byte) {
		t.Helper()
		if e := os.WriteFile(path, b, 0600); e != nil {
			t.Fatal(e)
		}
	}
	write(testfixture.Stash("02", true, [][]byte{testfixture.SetShield()}))
	r, e := Scan(c)
	if e != nil || !r.Found["set:4"] {
		t.Fatal(r, e)
	}
	write(testfixture.Stash("02", true, nil))
	r, e = Scan(c)
	if e != nil || !r.Found["set:4"] {
		t.Fatal("history lost", e)
	}
	c.Tracking = "owned"
	r, e = Scan(c)
	if e != nil || len(r.Found) != 0 {
		t.Fatal("owned stale", r, e)
	}
	before, _ := os.ReadFile(c.StateFile)
	write([]byte("SSS"))
	if _, e = Scan(c); e == nil {
		t.Fatal("corruption accepted")
	}
	after, _ := os.ReadFile(c.StateFile)
	if !bytes.Equal(before, after) {
		t.Fatal("history changed on error")
	}
	c.Mode = "sc"
	if _, e = Scan(c); e == nil {
		t.Fatal("missing SC accepted")
	}
	path = filepath.Join(c.SaveDir, c.StashName())
	write(testfixture.Stash("02", false, nil))
	c.Tracking = "ever-found"
	r, e = Scan(c)
	if e != nil || len(r.Found) != 0 {
		t.Fatal("HC leaked into SC", r, e)
	}
	c.Scope = "all"
	if _, e = Scan(c); e == nil {
		t.Fatal("all saves silently accepted")
	}
}
func TestCorruptStateAndSaveProtection(t *testing.T) {
	c := config.Default()
	c.SaveDir = t.TempDir()
	c.StateFile = filepath.Join(c.SaveDir, "history.json")
	path := filepath.Join(c.SaveDir, c.StashName())
	b := testfixture.Stash("01", false, nil)
	os.WriteFile(path, b, 0600)
	os.WriteFile(c.StateFile, []byte("{"), 0600)
	if _, e := Scan(c); e == nil {
		t.Fatal("corrupt state overwritten")
	}
	c.StateFile = path
	if _, e := Scan(c); e == nil {
		t.Fatal("game save destination accepted")
	}
	after, _ := os.ReadFile(path)
	if !bytes.Equal(b, after) {
		t.Fatal("save modified")
	}
}
