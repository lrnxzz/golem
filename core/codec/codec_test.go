package codec

import (
	"encoding/hex"
	"errors"
	"testing"
)

type id int32

func _bytes(t *testing.T, encoded string) []byte {
	t.Helper()

	raw, err := hex.DecodeString(encoded)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func _check[T comparable](
	t *testing.T,
	value T,
	encoded string,
	write func(*Writer, T),
	read func(*Reader) T,
) {
	t.Helper()

	var w Writer
	write(&w, value)
	if got := hex.EncodeToString(w.Bytes()); got != encoded {
		t.Errorf("%v wrote %s, want %s", value, got, encoded)
	}

	r := Read(_bytes(t, encoded))
	if got := read(r); got != value || r.Err() != nil || r.Len() != 0 {
		t.Errorf("%s read %v, want %v", encoded, got, value)
	}
}

func _int[T Integer](t *testing.T, value T, encoded string) {
	t.Helper()

	_check(
		t,
		value,
		encoded,
		(*Writer).Int[T],
		(*Reader).Int[T],
	)
}

func _float[T Float](t *testing.T, value T, encoded string) {
	t.Helper()

	_check(
		t,
		value,
		encoded,
		(*Writer).Float[T],
		(*Reader).Float[T],
	)
}

func _var[T Varint](t *testing.T, value T, encoded string) {
	t.Helper()

	_check(
		t,
		value,
		encoded,
		(*Writer).Var[T],
		(*Reader).Var[T],
	)
}

func _bool(t *testing.T, value bool, encoded string) {
	t.Helper()

	_check(
		t,
		value,
		encoded,
		(*Writer).Bool,
		(*Reader).Bool,
	)
}

func _str(t *testing.T, value string, encoded string) {
	t.Helper()

	_check(
		t,
		value,
		encoded,
		(*Writer).Str,
		(*Reader).Str,
	)
}

func TestInt(t *testing.T) {
	_int(t, int8(-2), "fe")
	_int(t, uint8(254), "fe")
	_int(t, int16(-2), "fffe")
	_int(t, uint16(258), "0102")
	_int(t, int32(-2), "fffffffe")
	_int(t, uint32(258), "00000102")
	_int(t, int64(-2), "fffffffffffffffe")
	_int(t, uint64(258), "0000000000000102")
	_int(t, id(258), "00000102")
}

func TestFloat(t *testing.T) {
	_float(t, float32(1), "3f800000")
	_float(t, float64(-2), "c000000000000000")
}

func TestVar(t *testing.T) {
	_var(t, int32(0), "00")
	_var(t, int32(127), "7f")
	_var(t, int32(128), "8001")
	_var(t, int32(-1), "ffffffff0f")
	_var(t, int64(128), "8001")
	_var(t, int64(-1), "ffffffffffffffffff01")
	_var(t, id(300), "ac02")
}

func TestBool(t *testing.T) {
	_bool(t, true, "01")
	_bool(t, false, "00")
}

func TestStr(t *testing.T) {
	_str(t, "", "00")
	_str(t, "abc", "03616263")
}

func TestFailureSticks(t *testing.T) {
	r := Read(_bytes(t, "0102"))

	r.Int[uint32]()
	first := r.Err()
	if first == nil {
		t.Fatal("reading four bytes out of two did not fail")
	}

	if got := r.Int[uint8](); got != 0 || !errors.Is(r.Err(), first) {
		t.Errorf("after the failure read %d with %v", got, r.Err())
	}
}

func TestVarTooLong(t *testing.T) {
	r := Read(_bytes(t, "808080808080"))

	if got := r.Var[int32](); got != 0 || r.Err() == nil {
		t.Errorf("six bytes read as %d with %v", got, r.Err())
	}
}

func TestCountBeyondPayload(t *testing.T) {
	r := Read(_bytes(t, "05ff"))

	if got := r.Count(); got != 0 || r.Err() == nil {
		t.Errorf("count read as %d with %v", got, r.Err())
	}
}
