package main

import (
	"fmt"

	"github.com/dave/jennifer/jen"
)

// indexes are the variables of loops inside loops, the outermost first.
var indexes = []string{
	"i",
	"j",
	"k",
}

// nestedOf is the rule for a struct that moves itself.
func nestedOf(g *generator, m member) (layout, error) {
	if !g.codes(m.of) {
		return nil, nil
	}
	return nested{}, nil
}

// fixedOf is the rule for an array of bytes.
func fixedOf(_ *generator, m member) (layout, error) {
	if !isByteArray(m.of) {
		return nil, nil
	}
	return fixed{}, nil
}

// listOf is the rule for a slice, except a slice of bytes.
func listOf(g *generator, m member) (layout, error) {
	if !isSlice(m.of) || isBytes(m.of) {
		return nil, nil
	}
	if m.depth == len(indexes) {
		return nil, fmt.Errorf("%s is too many lists deep", m.of)
	}

	element, err := g.layoutOf(m.item())
	if err != nil {
		return nil, err
	}

	return list{
		of:    spell(m.of),
		index: indexes[m.depth],

		element: element,
	}, nil
}

// optionalOf is the rule for a pointer, which only a scalar or a struct that
// moves itself can sit behind.
func optionalOf(g *generator, m member) (layout, error) {
	if !isPointer(m.of) {
		return nil, nil
	}
	pointee := m.pointee()

	element, err := g.layoutOf(pointee)
	if err != nil {
		return nil, err
	}

	_, isSingle := element.(single)
	_, isNested := element.(nested)
	if !isSingle && !isNested {
		return nil, fmt.Errorf("%s has no layout behind a pointer", pointee.of)
	}

	return optional{
		of: spell(pointee.of),

		element: element,
	}, nil
}

// nested is a struct with its own Encode and Decode.
type nested struct{}

func (nested) encode(body *jen.Group, value jen.Code) {
	body.Add(value).Dot(methodEncode).Call(jen.Id(writer))
}

func (nested) decode(body *jen.Group, target jen.Code) {
	body.Add(target).Dot(methodDecode).Call(jen.Id(reader))
}

// fixed is an array of bytes, which has no count.
type fixed struct{}

func (fixed) encode(body *jen.Group, value jen.Code) {
	body.Add(toWriter("Raw", whole(value)))
}

func (fixed) decode(body *jen.Group, target jen.Code) {
	raw := fromReader("Raw", jen.Len(target))

	body.Copy(whole(target), raw)
}

// whole is an array sliced from end to end.
func whole(array jen.Code) jen.Code {
	return jen.Add(array).Index(jen.Empty(), jen.Empty())
}

// list is a counted sequence of one layout.
type list struct {
	of    jen.Code
	index string

	element layout
}

func (l list) encode(body *jen.Group, value jen.Code) {
	body.Add(toWriter("Count", jen.Len(value)))

	body.For(l.each(value)).BlockFunc(func(inner *jen.Group) {
		l.element.encode(inner, l.item(value))
	})
}

func (l list) decode(body *jen.Group, target jen.Code) {
	body.Add(target).Op("=").Make(l.of, fromReader("Count"))

	body.For(l.each(target)).BlockFunc(func(inner *jen.Group) {
		l.element.decode(inner, l.item(target))
	})
}

// each is the clause of a loop over the indexes of a slice.
func (l list) each(slice jen.Code) jen.Code {
	return jen.Id(l.index).Op(":=").Range().Add(slice)
}

// item is the element of a slice at the index of the loop.
func (l list) item(slice jen.Code) jen.Code {
	return jen.Add(slice).Index(jen.Id(l.index))
}

// optional is a value behind a bool.
type optional struct {
	of jen.Code

	element layout
}

func (o optional) encode(body *jen.Group, value jen.Code) {
	present := jen.Add(value).Op("!=").Nil()

	body.Add(toWriter("Bool", present))

	body.If(present).BlockFunc(func(inner *jen.Group) {
		o.element.encode(inner, o.pointee(value))
	})
}

func (o optional) decode(body *jen.Group, target jen.Code) {
	body.If(fromReader("Bool")).BlockFunc(func(inner *jen.Group) {
		if value, isSingle := o.element.(single); isSingle {
			inner.Add(target).Op("=").New(value.read())
			return
		}

		inner.Add(target).Op("=").New(o.of)
		o.element.decode(inner, target)
	})
}

// pointee is what the element encodes. A nested struct takes the pointer,
// since its methods are on it, and a scalar takes the value behind it.
func (o optional) pointee(pointer jen.Code) jen.Code {
	if _, isNested := o.element.(nested); isNested {
		return pointer
	}
	return jen.Op("*").Add(pointer)
}
