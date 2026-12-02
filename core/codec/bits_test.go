package codec

import "testing"

func TestBits(t *testing.T) {
	var bits Bits

	bits.Put(int32(-3), 26)
	bits.Put(int32(5), 26)
	bits.Put(uint16(9), 12)

	packed := Unpack(bits.Value())
	first := packed.Take[int32](26)
	second := packed.Take[int32](26)
	third := packed.Take[uint16](12)

	if first != -3 || second != 5 || third != 9 {
		t.Errorf("got %d, %d and %d, want -3, 5 and 9", first, second, third)
	}
}

func TestBitsFillFromTheTop(t *testing.T) {
	const want = 0x1000000000000000

	var bits Bits
	bits.Put(uint8(1), 4)

	if got := bits.Value(); got != want {
		t.Errorf("got %#x, want %#x", got, want)
	}
}

func TestBitsKeepUnsignedFieldsPositive(t *testing.T) {
	const full = 0xfff

	var bits Bits
	bits.Put(uint16(full), 12)

	packed := Unpack(bits.Value())

	if got := packed.Take[uint16](12); got != full {
		t.Errorf("got %#x, want %#x", got, full)
	}
}
