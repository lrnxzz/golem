package main

import (
	"fmt"
	"strings"
)

// varintOf is the rule for a member tagged var.
func varintOf(_ *generator, m member) (layout, error) {
	if m.tag != tagVar {
		return nil, nil
	}
	if !is(m.of, varints) {
		return nil, fmt.Errorf("%s is not an int32 or an int64, so it cannot be tagged %s", m.of, tagVar)
	}

	return numberOf(methodVar, m.of), nil
}

// restOf is the rule for a member tagged rest.
func restOf(_ *generator, m member) (layout, error) {
	if m.tag != tagRest {
		return nil, nil
	}
	if !isBytes(m.of) {
		return nil, fmt.Errorf("%s is not bytes, so it cannot be tagged %s", m.of, tagRest)
	}

	return scalarOf(rest{}), nil
}

// namedOf is the rule for any other tag: the name of a codec, which the
// package has to declare as encodeX and decodeX.
func namedOf(g *generator, m member) (layout, error) {
	if m.tag == "" {
		return nil, nil
	}

	first := strings.ToUpper(m.tag[:1])
	codec := first + m.tag[1:]

	scope := g.target.Types.Scope()
	encoder := scope.Lookup("encode" + codec)
	decoder := scope.Lookup("decode" + codec)

	if encoder == nil || decoder == nil {
		return nil, fmt.Errorf("tag %s needs encode%s and decode%s in the package", m.tag, codec, codec)
	}

	return scalarOf(named{
		codec: codec,
	}), nil
}
