package main

import (
	"fmt"
	"go/ast"
	"reflect"
	"strconv"
)

// A field is one field of an annotated struct.
type field struct {
	name   string
	layout layout

	// spaced is set when a blank line sits above the field in the struct, so
	// the generated code keeps the same groups.
	spaced bool
}

// fields reads the fields of a struct, in order.
func (g *generator) fields(structure *ast.StructType) ([]field, error) {
	var fields []field
	var previous *ast.Field

	for _, declared := range structure.Fields.List {
		if len(declared.Names) == 0 {
			return nil, fmt.Errorf("an embedded field has no layout")
		}

		layout, err := g.layoutOf(member{
			of:  g.target.TypesInfo.TypeOf(declared.Type),
			tag: tagOf(declared),
		})
		if err != nil {
			return nil, fmt.Errorf("%s: %w", declared.Names[0].Name, err)
		}

		spaced := g.apart(previous, declared)
		for _, name := range declared.Names {
			fields = append(fields, field{
				name:   name.Name,
				layout: layout,

				spaced: spaced,
			})
			spaced = false
		}

		previous = declared
	}

	return fields, nil
}

// tagOf is what the tag of a field says to the generator.
func tagOf(declared *ast.Field) string {
	if declared.Tag == nil {
		return ""
	}

	literal, err := strconv.Unquote(declared.Tag.Value)
	if err != nil {
		return ""
	}

	return reflect.StructTag(literal).Get(tagKey)
}

// apart reports whether a blank line separates a field from the one before.
func (g *generator) apart(previous, next *ast.Field) bool {
	if previous == nil {
		return false
	}

	start := next.Pos()
	if next.Doc != nil {
		start = next.Doc.Pos()
	}

	above := g.target.Fset.Position(previous.End()).Line
	below := g.target.Fset.Position(start).Line
	gap := below - above

	return gap > 1
}
