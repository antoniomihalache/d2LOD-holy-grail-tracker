// Package bits reads Diablo's least-significant-bit-first fields.
package bits

import "io"

type Reader struct {
	data []byte
	pos  int
}

func New(data []byte) *Reader   { return &Reader{data: data} }
func (r *Reader) Position() int { return r.pos }

// Read is transactional: invalid widths and truncation do not advance the cursor.
func (r *Reader) Read(n int) (uint64, error) {
	if n < 0 || n > 64 {
		return 0, &WidthError{n}
	}
	if n > len(r.data)*8-r.pos {
		return 0, io.ErrUnexpectedEOF
	}
	var v uint64
	for i := 0; i < n; i++ {
		p := r.pos + i
		v |= uint64((r.data[p/8]>>uint(p%8))&1) << uint(i)
	}
	r.pos += n
	return v, nil
}

type WidthError struct{ Width int }

func (*WidthError) Error() string { return "bit width must be between 0 and 64" }
func (r *Reader) Align()          { r.pos = (r.pos + 7) &^ 7 }
