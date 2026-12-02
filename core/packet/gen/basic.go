package main

import (
	"go/types"
	"slices"
)

// integers are the basic types that Int moves.
var integers = []types.BasicKind{
	types.Int8,
	types.Uint8,
	types.Int16,
	types.Uint16,
	types.Int32,
	types.Uint32,
	types.Int64,
	types.Uint64,
}

// floats are the basic types that Float moves.
var floats = []types.BasicKind{
	types.Float32,
	types.Float64,
}

// varints are the basic types that Var moves.
var varints = []types.BasicKind{
	types.Int32,
	types.Int64,
}

// is reports whether a type is one of these basic types, or is defined on one.
func is(t types.Type, kinds []types.BasicKind) bool {
	basic, ok := t.Underlying().(*types.Basic)

	return ok && slices.Contains(kinds, basic.Kind())
}

// isExactly reports whether a type is this basic type itself.
func isExactly(t types.Type, kind types.BasicKind) bool {
	return types.Identical(t, types.Typ[kind])
}

func isPointer(t types.Type) bool {
	_, ok := t.Underlying().(*types.Pointer)

	return ok
}

func isSlice(t types.Type) bool {
	_, ok := t.Underlying().(*types.Slice)

	return ok
}

func isBytes(t types.Type) bool {
	slice, ok := t.Underlying().(*types.Slice)

	return ok && isExactly(slice.Elem(), types.Byte)
}

func isByteArray(t types.Type) bool {
	array, ok := t.Underlying().(*types.Array)

	return ok && isExactly(array.Elem(), types.Byte)
}
