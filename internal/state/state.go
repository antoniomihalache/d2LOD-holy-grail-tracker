package state

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Profile struct {
	Owned map[string]bool `json:"owned"`
	Ever  map[string]bool `json:"ever"`
}
type Store struct {
	Schema   int                `json:"schema"`
	Profiles map[string]Profile `json:"profiles"`
}

func Load(path string) (Store, error) {
	s := Store{Schema: 1, Profiles: map[string]Profile{}}
	b, e := os.ReadFile(path)
	if os.IsNotExist(e) {
		return s, nil
	}
	if e != nil {
		return s, e
	}
	if e = json.Unmarshal(b, &s); e != nil {
		return s, e
	}
	if s.Schema != 1 || s.Profiles == nil {
		return s, fmt.Errorf("invalid state schema")
	}
	return s, nil
}
func (s *Store) Update(key string, found map[string]bool) Profile {
	p := s.Profiles[key]
	if p.Ever == nil {
		p.Ever = map[string]bool{}
	}
	p.Owned = found
	for id, v := range found {
		if v {
			p.Ever[id] = true
		}
	}
	s.Profiles[key] = p
	return p
}

// Save replaces only a complete, synced JSON file. Never used for game saves.
func (s Store) Save(path string) error {
	b, e := json.MarshalIndent(s, "", "  ")
	if e != nil {
		return e
	}
	if e = os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(path), ".grail-*.tmp")
	if e != nil {
		return e
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if _, e = f.Write(b); e != nil {
		f.Close()
		return e
	}
	if e = f.Sync(); e != nil {
		f.Close()
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	return os.Rename(tmp, path)
}
