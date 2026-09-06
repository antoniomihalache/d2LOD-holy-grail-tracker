package bits

import (
	"errors"
	"io"
	"testing"
)

func TestRead(t *testing.T) {
	r := New([]byte{0x81, 0x23})
	a, e := r.Read(4)
	if a != 1 || e != nil {
		t.Fatal(a, e)
	}
	b, e := r.Read(8)
	if b != 0x38 || e != nil {
		t.Fatal(b, e)
	}
	p := r.Position()
	if _, e = r.Read(5); !errors.Is(e, io.ErrUnexpectedEOF) || r.Position() != p {
		t.Fatal(e)
	}
	if _, e = r.Read(65); e == nil {
		t.Fatal("width accepted")
	}
	r.Align()
	if r.Position() != 16 {
		t.Fatal(r.Position())
	}
}
func Test64(t *testing.T) {
	r := New([]byte{255, 255, 255, 255, 255, 255, 255, 255})
	v, e := r.Read(64)
	if v != ^uint64(0) || e != nil {
		t.Fatal(v, e)
	}
}
