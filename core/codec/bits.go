package codec

// Bits packs and unpacks the fields of one Long, the most significant first.
// The zero value is ready to Put.
type Bits struct {
	value uint64
	used  int
}

// Unpack starts taking the fields packed in value.
func Unpack(value uint64) Bits {
	return Bits{
		value: value,
	}
}

// Value is the fields put so far.
func (b *Bits) Value() uint64 {
	return b.value
}

// Put adds the low width bits of v right below the fields already there.
func (b *Bits) Put[T Integer](v T, width int) {
	field := uint64(v) << (64 - width) >> (64 - width)

	b.used += width
	b.value |= field << (64 - b.used)
}

// Take removes the next width bits and returns them as a T, sign included.
func (b *Bits) Take[T Integer](width int) T {
	rest := b.value << b.used
	b.used += width

	if signed[T]() {
		return T(int64(rest) >> (64 - width))
	}
	return T(rest >> (64 - width))
}
