// Package plugy parses read-only classic PlugY shared stash containers.
package plugy

import (
	"bytes"
	"d2grail/internal/d2"
	"encoding/binary"
	"fmt"
	"io"
)

const MaxBytes = 64 << 20

type Page struct {
	Name  string    `json:"name"`
	Flags uint32    `json:"flags"`
	Items []d2.Item `json:"items"`
}
type Stash struct {
	Version string `json:"version"`
	Gold    uint32 `json:"gold"`
	Pages   []Page `json:"pages"`
}

func Parse(data []byte) (*Stash, error) {
	if len(data) > MaxBytes {
		return nil, fmt.Errorf("stash exceeds 64 MiB limit")
	}
	r := bytes.NewReader(data)
	var header [6]byte
	if _, e := io.ReadFull(r, header[:]); e != nil {
		return nil, e
	}
	if string(header[:4]) != "SSS\x00" {
		return nil, fmt.Errorf("not a PlugY shared stash (expected SSS)")
	}
	s := &Stash{Version: string(header[4:])}
	switch s.Version {
	case "01":
	case "02":
		if e := binary.Read(r, binary.LittleEndian, &s.Gold); e != nil {
			return nil, e
		}
	default:
		return nil, fmt.Errorf("unsupported PlugY version %q", s.Version)
	}
	var count uint32
	if e := binary.Read(r, binary.LittleEndian, &count); e != nil {
		return nil, e
	}
	if count > 100000 || uint64(count)*7 > uint64(r.Len()) {
		return nil, fmt.Errorf("invalid page count %d", count)
	}
	for p := uint32(0); p < count; p++ {
		page, e := readPage(r)
		if e != nil {
			return nil, fmt.Errorf("page %d: %w", p+1, e)
		}
		s.Pages = append(s.Pages, page)
	}
	if r.Len() != 0 {
		return nil, fmt.Errorf("%d unexplained trailing bytes", r.Len())
	}
	return s, nil
}
func readPage(r *bytes.Reader) (Page, error) {
	p := Page{}
	var magic [2]byte
	if _, e := io.ReadFull(r, magic[:]); e != nil {
		return p, e
	}
	if string(magic[:]) != "ST" {
		return p, fmt.Errorf("missing ST page header")
	}
	start, _ := r.Seek(0, io.SeekCurrent)
	// PlugY detects old pages by looking for JM immediately after the page-name NUL.
	name, e := readName(r)
	if e == nil {
		_, e = io.ReadFull(r, magic[:])
	}
	if e != nil || string(magic[:]) != "JM" {
		r.Seek(start, io.SeekStart)
		if e = binary.Read(r, binary.LittleEndian, &p.Flags); e != nil {
			return p, e
		}
		if name, e = readName(r); e != nil {
			return p, e
		}
		if _, e = io.ReadFull(r, magic[:]); e != nil {
			return p, e
		}
		if string(magic[:]) != "JM" {
			return p, fmt.Errorf("missing JM item list")
		}
	}
	p.Name = name
	var count uint16
	if e = binary.Read(r, binary.LittleEndian, &count); e != nil {
		return p, e
	}
	if int(count) > r.Len()/4 {
		return p, fmt.Errorf("impossible item count %d", count)
	}
	p.Items, e = d2.ReadList(r, int(count))
	return p, e
}
func readName(r *bytes.Reader) (string, error) {
	b := make([]byte, 0, 20)
	for n := 0; n <= 20; n++ {
		c, e := r.ReadByte()
		if e != nil {
			return "", e
		}
		if c == 0 {
			return string(b), nil
		}
		b = append(b, c)
	}
	return "", fmt.Errorf("page name exceeds 20 bytes")
}
