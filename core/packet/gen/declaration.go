package main

import (
	"fmt"
	"go/ast"
	"go/types"
	"iter"
)

// A declaration is an annotated struct: its name, its place in the protocol
// when it is a packet, and the layout of its fields.
type declaration struct {
	name     string
	identity *identity

	fields []field

	// handwritten is set when the struct has an Encode and a Decode of its
	// own, so the generator writes neither.
	handwritten bool
}

// An annotation is a struct and the directive above it.
type annotation struct {
	spec      *ast.TypeSpec
	directive *directive
}

// declarations reads every annotated struct of the target, in source order.
func (g *generator) declarations() ([]*declaration, error) {
	var found []annotation
	for spec, doc := range g.typeSpecs() {
		directive := readDirective(doc)
		if directive == nil {
			continue
		}

		object := g.target.TypesInfo.Defs[spec.Name]
		g.annotated[object.(*types.TypeName)] = true

		found = append(found, annotation{
			spec:      spec,
			directive: directive,
		})
	}

	var declared []*declaration
	for _, annotated := range found {
		declaration, err := g.declare(annotated)
		if err != nil {
			return nil, g.errorAt(annotated.spec, err)
		}
		declared = append(declared, declaration)
	}

	return declared, unique(declared)
}

// declare reads one annotated struct.
func (g *generator) declare(annotated annotation) (*declaration, error) {
	name := annotated.spec.Name.Name

	structure, ok := annotated.spec.Type.(*ast.StructType)
	if !ok {
		return nil, fmt.Errorf("%s is not a struct", name)
	}

	identity, err := g.identityOf(annotated.directive)
	if err != nil {
		return nil, err
	}

	fields, err := g.fields(structure)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}

	object := g.target.TypesInfo.Defs[annotated.spec.Name]

	return &declaration{
		name:     name,
		identity: identity,

		fields: fields,

		handwritten: g.handwritten(object.Type()),
	}, nil
}

// typeSpecs walks every type the target declares, with its doc comment.
func (g *generator) typeSpecs() iter.Seq2[*ast.TypeSpec, *ast.CommentGroup] {
	return func(yield func(*ast.TypeSpec, *ast.CommentGroup) bool) {
		for _, file := range g.target.Syntax {
			for _, decl := range file.Decls {
				group, ok := decl.(*ast.GenDecl)
				if !ok {
					continue
				}

				for _, spec := range group.Specs {
					typeSpec, ok := spec.(*ast.TypeSpec)
					if !ok {
						continue
					}

					doc := typeSpec.Doc
					if doc == nil {
						doc = group.Doc
					}
					if !yield(typeSpec, doc) {
						return
					}
				}
			}
		}
	}
}

// unique reports two packets that claim the same state, bound and id.
func unique(declared []*declaration) error {
	taken := map[string]string{}

	for _, declaration := range declared {
		if declaration.identity == nil {
			continue
		}

		place := declaration.identity.String()
		if owner, ok := taken[place]; ok {
			return fmt.Errorf("%s and %s are both %s", owner, declaration.name, place)
		}
		taken[place] = declaration.name
	}
	return nil
}

// errorAt is an error that starts with the file and the line of a node.
func (g *generator) errorAt(node ast.Node, err error) error {
	place := g.target.Fset.Position(node.Pos())

	return fmt.Errorf("%s: %w", place, err)
}
