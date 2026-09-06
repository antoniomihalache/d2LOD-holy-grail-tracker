// Package testfixture constructs synthetic records. No game assets or user saves.
package testfixture

import (
	"bytes"
	"encoding/binary"
)

type writer struct {
	b []byte
	p int
}

func (w *writer) put(v uint64, n int) {
	for i := 0; i < n; i++ {
		if w.p/8 >= len(w.b) {
			w.b = append(w.b, 0)
		}
		w.b[w.p/8] |= byte((v>>uint(i))&1) << uint(w.p%8)
		w.p++
	}
}
func base(code string, simple bool, quality, id, runeword uint64, sockets int) *writer {
	w := &writer{}
	w.put('J', 8)
	w.put('M', 8)
	flags := uint64(1 << 4)
	if simple {
		flags |= 1 << 21
	}
	if runeword != 0 {
		flags |= 1 << 26
	}
	if sockets > 0 {
		flags |= 1 << 11
	}
	w.put(flags, 32)
	w.put(101, 8)
	w.put(0, 17)
	w.put(5, 3)
	for _, c := range []byte(code + " ") {
		w.put(uint64(c), 8)
	}
	w.put(uint64(sockets), 3)
	if !simple {
		w.put(123456, 32)
		w.put(80, 7)
		w.put(quality, 4)
		w.put(0, 1)
		w.put(0, 1)
		if quality == 5 || quality == 7 {
			w.put(id, 12)
		}
		if runeword != 0 {
			w.put(runeword, 12)
			w.put(0, 4)
		}
		w.put(0, 1)
	}
	return w
}
func Rune(code string) []byte { return base(code, true, 0, 0, 0, 0).b }
func Unique(id uint64) []byte { w := base("rin", false, 7, id, 0, 0); w.put(511, 9); return w.b }
func SetShield() []byte {
	w := base("buc", false, 5, 4, 0, 0)
	w.put(15, 11)
	w.put(12, 8)
	w.put(12, 8)
	w.put(0, 1)
	w.put(0, 5)
	w.put(511, 9)
	return w.b
}
func Runeword() []byte {
	w := base("crs", false, 2, 0, 59, 1)
	w.put(0, 8)
	w.put(1, 4)
	w.put(511, 9)
	w.put(511, 9)
	child := Rune("r30")
	child[7] |= 6 << 2 // socket location field starts at bit 58
	return append(w.b, child...)
}
func Stash(version string, flags bool, pages ...[][]byte) []byte {
	var b bytes.Buffer
	b.WriteString("SSS\x00" + version)
	if version == "02" {
		binary.Write(&b, binary.LittleEndian, uint32(123))
	}
	binary.Write(&b, binary.LittleEndian, uint32(len(pages)))
	for _, items := range pages {
		b.WriteString("ST")
		if flags {
			binary.Write(&b, binary.LittleEndian, uint32(1))
		}
		b.WriteString("Test\x00JM")
		binary.Write(&b, binary.LittleEndian, uint16(len(items)))
		for _, item := range items {
			b.Write(item)
		}
	}
	return b.Bytes()
}
