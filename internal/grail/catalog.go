package grail

import (
	"d2grail/internal/d2"
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed lod-1.14d.json
var data []byte

type Entry struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
}
type Catalog struct {
	Version string  `json:"version"`
	Entries []Entry `json:"entries"`
}

func Load(version string) (Catalog, error) {
	var c Catalog
	if version != "lod-1.14d" {
		return c, fmt.Errorf("unsupported game version %q", version)
	}
	if e := json.Unmarshal(data, &c); e != nil {
		return c, e
	}
	return c, nil
}
func (c Catalog) Found(items []d2.Item) map[string]bool {
	valid := map[string]bool{}
	for _, e := range c.Entries {
		valid[e.ID] = true
	}
	out := map[string]bool{}
	var visit func([]d2.Item)
	visit = func(list []d2.Item) {
		for _, i := range list {
			if valid[i.GrailID] {
				out[i.GrailID] = true
			}
			visit(i.Socketed)
		}
	}
	visit(items)
	return out
}

type Progress struct {
	Found int `json:"found"`
	Total int `json:"total"`
}

func (c Catalog) Progress(found map[string]bool) map[string]Progress {
	out := map[string]Progress{}
	for _, e := range c.Entries {
		p := out[e.Category]
		p.Total++
		if found[e.ID] {
			p.Found++
		}
		out[e.Category] = p
	}
	out["total_items"] = Progress{Found: out["unique"].Found + out["set"].Found, Total: out["unique"].Total + out["set"].Total}
	return out
}

// Label applies catalog spelling and variant names to known grail items.
func (c Catalog) Label(items []d2.Item) {
	names := map[string]string{}
	for _, e := range c.Entries {
		names[e.ID] = e.Name
	}
	var visit func([]d2.Item)
	visit = func(list []d2.Item) {
		for i := range list {
			if n, ok := names[list[i].GrailID]; ok {
				list[i].Name = n
			}
			visit(list[i].Socketed)
		}
	}
	visit(items)
}

// Tracked hides retired catalog entries without deleting old history.
func (c Catalog) Tracked(found map[string]bool) map[string]bool {
	out := map[string]bool{}
	for _, e := range c.Entries {
		if found[e.ID] {
			out[e.ID] = true
		}
	}
	return out
}
