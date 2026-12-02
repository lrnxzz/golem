package main

import (
	"go/types"
	"path/filepath"
)

// handwritten reports whether a type has an Encode and a Decode that the
// generator did not write.
func (g *generator) handwritten(t types.Type) bool {
	return g.byHand(t, methodEncode) && g.byHand(t, methodDecode)
}

// byHand reports whether a type has a method declared outside the generated file.
func (g *generator) byHand(t types.Type, name string) bool {
	object, _, _ := types.LookupFieldOrMethod(t, true, nil, name)

	method, isMethod := object.(*types.Func)
	if !isMethod {
		return false
	}

	file := g.target.Fset.Position(method.Pos()).Filename

	return filepath.Base(file) != generated
}
