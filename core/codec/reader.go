// Package codec reads and writes the data types of the protocol.
package codec

import (
	"math"

	"github.com/lrnxzz/golem/core/errs"
)

// A Reader decodes one payload. After the first failure every read returns zero.
type Reader struct {
	buf []byte
	off int

	err *errs.Error
}

// Read starts reading a payload.
func Read(payload []byte) *Reader {
	return &Reader{
		buf: payload,
	}
}

// Err is the failure that stopped the reader, a Malformed errs.Error.
func (r *Reader) Err() error {
	if r.err == nil {
		return nil
	}
	return r.err
}

// Len is the number of bytes left.
func (r *Reader) Len() int {
	return len(r.buf) - r.off
}

// Done ends the read. Bytes left unread are a failure too.
func (r *Reader) Done() error {
	if r.Len() > 0 {
		r.fail("payload has %d bytes left unread", r.Len())
	}
	return r.Err()
}

// fail keeps the first failure, at the byte where it happened.
func (r *Reader) fail(format string, args ...any) {
	if r.err == nil {
		r.err = errs.Malformed.Newf(format, args...).At(r.off)
	}
}

// Raw returns the next n bytes without copying them.
func (r *Reader) Raw(n int) []byte {
	if r.err != nil {
		return nil
	}
	if n < 0 || n > r.Len() {
		r.fail("value needs %d bytes and the payload has %d left", n, r.Len())
		return nil
	}

	raw := r.buf[r.off : r.off+n]
	r.off += n
	return raw
}

// Rest returns every byte left without copying them.
func (r *Reader) Rest() []byte {
	return r.Raw(r.Len())
}

// Int reads a big-endian integer as wide as T.
func (r *Reader) Int[T Integer]() T {
	var v uint64
	for _, b := range r.Raw(bits[T]() / 8) {
		v = v<<8 | uint64(b)
	}
	return T(v)
}

// Float reads an IEEE 754 number as wide as T.
func (r *Reader) Float[T Float]() T {
	if bits[T]() == 32 {
		return T(math.Float32frombits(r.Int[uint32]()))
	}
	return T(math.Float64frombits(r.Int[uint64]()))
}

// Var reads a VarInt or a VarLong, whichever is as wide as T.
func (r *Reader) Var[T Varint]() T {
	var v uint64
	for shift := 0; shift < bits[T](); shift += 7 {
		b := r.Int[uint8]()
		v |= uint64(b&0x7f) << shift
		if b < 0x80 {
			return T(v)
		}
	}

	r.fail("variable-length number does not end within %d bits", bits[T]())
	return 0
}

func (r *Reader) Bool() bool {
	return r.Int[uint8]() != 0
}

// Count reads the length of a string or a list, which must fit the bytes left.
func (r *Reader) Count() int {
	n := int(r.Var[int32]())
	if n < 0 || n > r.Len() {
		r.fail("count of %d does not fit the %d bytes left", n, r.Len())
		return 0
	}
	return n
}

// Str reads a string. Named String, it would run whenever a Reader is printed.
func (r *Reader) Str() string {
	return string(r.Raw(r.Count()))
}
