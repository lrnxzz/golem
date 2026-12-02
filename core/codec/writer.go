package codec

import "math"

// A Writer encodes one payload. The zero value is ready to use.
type Writer struct {
	buf []byte
}

// Bytes is the payload written so far.
func (w *Writer) Bytes() []byte {
	return w.buf
}

// Reset empties the writer and keeps its memory for the next payload.
func (w *Writer) Reset() {
	w.buf = w.buf[:0]
}

func (w *Writer) Raw(raw []byte) {
	w.buf = append(w.buf, raw...)
}

// Int writes a big-endian integer as wide as T.
func (w *Writer) Int[T Integer](v T) {
	for shift := bits[T]() - 8; shift >= 0; shift -= 8 {
		w.buf = append(w.buf, byte(v>>shift))
	}
}

// Float writes an IEEE 754 number as wide as T.
func (w *Writer) Float[T Float](v T) {
	if bits[T]() == 32 {
		w.Int(math.Float32bits(float32(v)))
		return
	}
	w.Int(math.Float64bits(float64(v)))
}

// Var writes a VarInt or a VarLong, whichever is as wide as T. The shifts clear
// the sign bits that widening v to 64 bits copies above its width.
func (w *Writer) Var[T Varint](v T) {
	spare := 64 - bits[T]()
	u := uint64(v) << spare >> spare

	for ; u >= 0x80; u >>= 7 {
		w.buf = append(w.buf, byte(u)|0x80)
	}
	w.buf = append(w.buf, byte(u))
}

func (w *Writer) Bool(v bool) {
	if v {
		w.buf = append(w.buf, 1)
		return
	}
	w.buf = append(w.buf, 0)
}

// Count writes the length of a string or a list.
func (w *Writer) Count(n int) {
	w.Var(int32(n))
}

func (w *Writer) Str(s string) {
	w.Count(len(s))
	w.buf = append(w.buf, s...)
}
