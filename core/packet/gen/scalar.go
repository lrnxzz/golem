package main

import (
	"go/types"

	"github.com/dave/jennifer/jen"
)

// The methods that move a scalar, the same on codec.Writer and codec.Reader.
const (
	methodInt   = "Int"
	methodFloat = "Float"
	methodVar   = "Var"
	methodBool  = "Bool"
	methodStr   = "Str"
)

// integerOf is the rule for a fixed-width integer.
func integerOf(_ *generator, m member) (layout, error) {
	if !is(m.of, integers) {
		return nil, nil
	}
	return numberOf(methodInt, m.of), nil
}

// floatOf is the rule for a float.
func floatOf(_ *generator, m member) (layout, error) {
	if !is(m.of, floats) {
		return nil, nil
	}
	return numberOf(methodFloat, m.of), nil
}

// boolOf is the rule for a bool.
func boolOf(_ *generator, m member) (layout, error) {
	if !isExactly(m.of, types.Bool) {
		return nil, nil
	}
	return plainOf(methodBool), nil
}

// stringOf is the rule for a string.
func stringOf(_ *generator, m member) (layout, error) {
	if !isExactly(m.of, types.String) {
		return nil, nil
	}
	return plainOf(methodStr), nil
}

// countedOf is the rule for bytes, which go behind their count.
func countedOf(_ *generator, m member) (layout, error) {
	if !isBytes(m.of) {
		return nil, nil
	}
	return scalarOf(counted{}), nil
}

// scalarOf is the layout of a scalar.
func scalarOf(s scalar) layout {
	return single{
		scalar: s,
	}
}

// numberOf is the layout of a number that a method moves.
func numberOf(method string, t types.Type) layout {
	return scalarOf(number{
		method: method,
		of:     spell(t),
	})
}

// plainOf is the layout of a bool or a string that a method moves.
func plainOf(method string) layout {
	return scalarOf(plain{
		method: method,
	})
}

// number is an integer, a float or a varint. Its method is Int, Float or Var,
// on both the Writer and the Reader.
type number struct {
	method string
	of     jen.Code
}

func (n number) write(value jen.Code) jen.Code {
	return toWriter(n.method, value)
}

func (n number) read() jen.Code {
	return jen.Id(reader).Dot(n.method).Types(n.of).Call()
}

// plain is a bool or a string. Its method is Bool or Str.
type plain struct {
	method string
}

func (p plain) write(value jen.Code) jen.Code {
	return toWriter(p.method, value)
}

func (p plain) read() jen.Code {
	return fromReader(p.method)
}

// counted is bytes behind their count.
type counted struct{}

func (counted) write(value jen.Code) jen.Code {
	count := toWriter("Count", jen.Len(value))
	raw := toWriter("Raw", value)

	return count.Line().Add(raw)
}

func (counted) read() jen.Code {
	count := fromReader("Count")
	raw := fromReader("Raw", count)

	return jen.Qual("bytes", "Clone").Call(raw)
}

// rest is bytes that run to the end of the payload.
type rest struct{}

func (rest) write(value jen.Code) jen.Code {
	return toWriter("Raw", value)
}

func (rest) read() jen.Code {
	raw := fromReader("Rest")

	return jen.Qual("bytes", "Clone").Call(raw)
}

// named is a codec the package wrote by hand, as encodeX and decodeX.
type named struct {
	codec string
}

func (n named) write(value jen.Code) jen.Code {
	return jen.Id("encode"+n.codec).Call(jen.Id(writer), value)
}

func (n named) read() jen.Code {
	return jen.Id("decode" + n.codec).Call(jen.Id(reader))
}
