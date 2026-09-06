package grail

import (
	"d2grail/internal/d2"
	"testing"
)

func TestClassicCatalog(t *testing.T) {
	c, e := Load("lod-1.14d")
	if e != nil {
		t.Fatal(e)
	}
	seen := map[string]bool{}
	for _, v := range c.Entries {
		if seen[v.ID] {
			t.Fatal("duplicate", v.ID)
		}
		seen[v.ID] = true
	}
	for _, id := range []string{"unique:381", "unique:359", "unique:400", "runeword:59", "runeword:86"} {
		if !seen[id] {
			t.Fatal("missing", id)
		}
	}
	for _, id := range []string{"unique:29", "unique:263", "runeword:124", "runeword:131"} {
		if seen[id] {
			t.Fatal("disabled entry", id)
		}
	}
	for k, n := range map[string]int{"unique": 375, "set": 127, "runeword": 77} {
		if c.Progress(nil)[k].Total != n {
			t.Fatal(k)
		}
	}
	if _, e = Load("d2r"); e == nil {
		t.Fatal("D2R accepted")
	}
	found := c.Found([]d2.Item{{GrailID: "set:4"}, {GrailID: "set:4"}, {GrailID: "rune:r99"}, {Socketed: []d2.Item{{GrailID: "rune:r30"}}}})
	if len(found) != 1 || !found["set:4"] {
		t.Fatal(found)
	}
}

func TestTotalsExcludeRunesAndRunewords(t *testing.T) {
	c, _ := Load("lod-1.14d")
	found := map[string]bool{"unique:381": true, "set:4": true, "set:5": true, "runeword:59": true, "rune:r01": true}
	p := c.Progress(found)
	if p["total_items"].Found != 3 || p["total_items"].Total != 502 {
		t.Fatal(p)
	}
	if _, ok := p["rune"]; ok {
		t.Fatal("runes still tracked")
	}
	if p["runeword"].Found != 1 {
		t.Fatal("runeword lost")
	}
	if c.Tracked(found)["rune:r01"] {
		t.Fatal("legacy rune history leaked")
	}
	for _, e := range c.Entries {
		if e.Category == "rune" {
			t.Fatal("rune in catalog")
		}
	}
}

func TestFacetGroupingAndQuestExclusion(t *testing.T) {
	c, _ := Load("lod-1.14d")
	for _, pair := range [][2]string{{"unique:392", "unique:396"}, {"unique:393", "unique:397"}, {"unique:394", "unique:398"}, {"unique:395", "unique:399"}} {
		for _, ids := range [][]string{{pair[0]}, {pair[1]}, {pair[0], pair[1]}} {
			items := []d2.Item{}
			history := map[string]bool{}
			for _, id := range ids {
				items = append(items, d2.Item{GrailID: id})
				history[id] = true
			}
			got := c.Found(items)
			if len(got) != 1 || !got[pair[0]] {
				t.Fatal("live scan", got)
			}
			got = c.Tracked(history)
			if len(got) != 1 || !got[pair[0]] {
				t.Fatal("historical scan", got)
			}
			if c.Progress(history)["total_items"].Found != 1 {
				t.Fatal("double counted history")
			}
		}
	}
	for _, id := range []string{"unique:123", "unique:124", "unique:125", "unique:126", "unique:127", "unique:128"} {
		if len(c.Found([]d2.Item{{GrailID: id}})) != 0 || len(c.Tracked(map[string]bool{id: true})) != 0 {
			t.Fatal("quest item counted", id)
		}
	}
}
