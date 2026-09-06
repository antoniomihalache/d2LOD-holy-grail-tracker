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
			id := canonicalID(i.GrailID)
			if valid[id] {
				out[id] = true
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
	found = c.Tracked(found)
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
			if n, ok := names[canonicalID(list[i].GrailID)]; ok {
				list[i].Name = n
			}
			visit(list[i].Socketed)
		}
	}
	visit(items)
}

// canonicalID groups the level-up Facets with their matching death variants.
// Keep binary IDs in decoded items; only grail identity is grouped.
func canonicalID(id string) string {
	switch id {
	case "unique:396":
		return "unique:392"
	case "unique:397":
		return "unique:393"
	case "unique:398":
		return "unique:394"
	case "unique:399":
		return "unique:395"
	default:
		return id
	}
}

// Tracked folds historical Facet variants and excludes retired entries.
// Old history is preserved on disk, so no destructive migration is needed.
func (c Catalog) Tracked(found map[string]bool) map[string]bool {
	valid := map[string]bool{}
	for _, e := range c.Entries {
		valid[e.ID] = true
	}
	out := map[string]bool{}
	for id, v := range found {
		id = canonicalID(id)
		if v && valid[id] {
			out[id] = true
		}
	}
	return out
}
