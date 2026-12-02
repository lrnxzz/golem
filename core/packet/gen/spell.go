package main

import (
	"go/types"

	"github.com/dave/jennifer/jen"
)

// spell writes a type the way the generated file refers to it.
func spell(t types.Type) jen.Code {
	switch t := types.Unalias(t).(type) {
	case *types.Named:
		object := t.Obj()

		return jen.Qual(object.Pkg().Path(), object.Name())
	case *types.Pointer:
		return jen.Op("*").Add(spell(t.Elem()))
	case *types.Slice:
		return jen.Index().Add(spell(t.Elem()))
	case *types.Array:
		length := jen.Lit(int(t.Len()))
		return jen.Index(length).Add(spell(t.Elem()))
	}

	return jen.Id(t.String())
}
