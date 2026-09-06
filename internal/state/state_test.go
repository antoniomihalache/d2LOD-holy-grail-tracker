package state

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReplaceAndLock(t *testing.T) {
	p := filepath.Join(t.TempDir(), "nested", "state.json")
	unlock, e := Lock(p)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = Lock(p); e == nil {
		t.Fatal("second writer acquired lock")
	}
	unlock()
	unlock, e = Lock(p)
	if e != nil {
		t.Fatal(e)
	}
	defer unlock()
	s, e := Load(p)
	if e != nil {
		t.Fatal(e)
	}
	s.Update("hc", map[string]bool{"rune:r01": true})
	if e = s.Save(p); e != nil {
		t.Fatal(e)
	}
	s.Update("hc", map[string]bool{})
	if e = s.Save(p); e != nil {
		t.Fatal(e)
	}
	s, e = Load(p)
	if e != nil || !s.Profiles["hc"].Ever["rune:r01"] || len(s.Profiles["hc"].Owned) != 0 {
		t.Fatal(s, e)
	}
	os.WriteFile(p, []byte("{"), 0600)
	if _, e = Load(p); e == nil {
		t.Fatal("corruption ignored")
	}
}
