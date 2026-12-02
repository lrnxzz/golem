package codec

import "unsafe"

// Integer is the protocol's Byte, Short, Int and Long, and any type defined on
// one of them.
type Integer interface {
	~int8 | ~uint8 | ~int16 | ~uint16 | ~int32 | ~uint32 | ~int64 | ~uint64
}

// Float is the protocol's Float and Double.
type Float interface {
	~float32 | ~float64
}

// Varint is the protocol's VarInt and VarLong.
type Varint interface {
	~int32 | ~int64
}

// signed reports whether T has a sign.
func signed[T Integer]() bool {
	var zero T
	return zero-1 < zero
}

// bits is the width of T in the protocol.
func bits[T Integer | Float]() int {
	var v T
	return 8 * int(unsafe.Sizeof(v))
}
