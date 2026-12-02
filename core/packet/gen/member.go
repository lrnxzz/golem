package main

import "go/types"

// A member is a value to lay out: a field of a struct, or what a field holds.
type member struct {
	of  types.Type
	tag string

	// depth counts the lists the member is inside.
	depth int
}

// pointee is the member a pointer points to.
func (m member) pointee() member {
	pointer := m.of.Underlying().(*types.Pointer)

	return member{
		of:  pointer.Elem(),
		tag: m.tag,

		depth: m.depth,
	}
}

// item is the member a slice holds, one list deeper.
func (m member) item() member {
	slice := m.of.Underlying().(*types.Slice)

	return member{
		of:  slice.Elem(),
		tag: m.tag,

		depth: m.depth + 1,
	}
}
