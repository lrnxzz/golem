package main

import (
	"fmt"
	"go/types"
)

const (
	// tagKey is the struct tag the generator reads.
	tagKey = "golem"

	// tagVar lays a number out as a VarInt or a VarLong.
	tagVar = "var"

	// tagRest lays bytes out with no count, up to the end of the payload.
	tagRest = "rest"
)

// A rule lays a member out, or answers nothing when the member is not its.
type rule func(g *generator, m member) (layout, error)

// rules are tried in order, and the first one that answers wins. It is a
// function because the rules of lists and pointers call layoutOf back.
func rules() []rule {
	return []rule{
		nestedOf,
		optionalOf,
		listOf,

		varintOf,
		restOf,
		namedOf,

		integerOf,
		floatOf,
		boolOf,
		stringOf,
		countedOf,
		fixedOf,
	}
}

// layoutOf picks the layout of a member.
func (g *generator) layoutOf(m member) (layout, error) {
	m.of = types.Unalias(m.of)

	for _, rule := range rules() {
		found, err := rule(g, m)
		if found != nil || err != nil {
			return found, err
		}
	}

	return nil, fmt.Errorf("%s has no layout", m.of)
}

// codes reports whether a type moves itself: it is annotated, or it has an
// Encode and a Decode of its own.
func (g *generator) codes(t types.Type) bool {
	named, ok := t.(*types.Named)
	if !ok {
		return false
	}
	if g.annotated[named.Obj()] {
		return true
	}

	return hasMethod(t, methodEncode) && hasMethod(t, methodDecode)
}

// hasMethod reports whether a type, or a pointer to it, has a method.
func hasMethod(t types.Type, name string) bool {
	object, _, _ := types.LookupFieldOrMethod(t, true, nil, name)
	_, isMethod := object.(*types.Func)

	return isMethod
}
