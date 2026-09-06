package plugy

import (
	"d2grail/internal/testfixture"
	"testing"
)

func TestVersionsAndPages(t *testing.T) {
	for _, v := range []string{"01", "02"} {
		for _, flags := range []bool{false, true} {
			b := testfixture.Stash(v, flags, [][]byte{testfixture.SetShield(), testfixture.Rune("r01"), testfixture.Rune("r03")}, nil)
			s, e := Parse(b)
			if e != nil {
				t.Fatal(v, flags, e)
			}
			if len(s.Pages) != 2 || len(s.Pages[0].Items) != 3 || s.Pages[0].Items[0].GrailID != "set:4" {
				t.Fatalf("%+v", s)
			}
			for n := 0; n < len(b); n++ {
				if _, e := Parse(b[:n]); e == nil {
					t.Fatalf("accepted truncation %d/%d", n, len(b))
				}
			}
			if _, e := Parse(append(b, 0)); e == nil {
				t.Fatal("trailing byte accepted")
			}
		}
	}
}
func TestExtendedAndSockets(t *testing.T) {
	s, e := Parse(testfixture.Stash("02", true, [][]byte{testfixture.Unique(122), testfixture.Runeword()}))
	if e != nil {
		t.Fatal(e)
	}
	i := s.Pages[0].Items
	if i[0].GrailID != "unique:122" || i[1].GrailID != "runeword:59" || len(i[1].Socketed) != 1 || i[1].Socketed[0].GrailID != "rune:r30" {
		t.Fatalf("%+v", i)
	}
}
func FuzzParse(f *testing.F) {
	f.Add(testfixture.Stash("02", true, [][]byte{testfixture.Rune("r01")}))
	f.Add([]byte("SSS\x0001"))
	f.Fuzz(func(t *testing.T, b []byte) {
		if len(b) < 100000 {
			Parse(b)
		}
	})
}
