package main

import "github.com/dave/jennifer/jen"

const (
	// receiver is the name a generated method gives to its packet.
	receiver = "p"

	// writer is the name a generated Encode gives to its codec.Writer.
	writer = "w"

	// reader is the name a generated Decode gives to its codec.Reader.
	reader = "r"
)

// The methods the generator writes on a packet.
const (
	methodIdentity = "Identity"
	methodEncode   = "Encode"
	methodDecode   = "Decode"
)

// A layout writes the code that moves one field in and out of a payload.
type layout interface {
	// encode adds the statements that write value.
	encode(body *jen.Group, value jen.Code)

	// decode adds the statements that fill target.
	decode(body *jen.Group, target jen.Code)
}

// A scalar is a field that one expression reads, so it also fits inside new.
type scalar interface {
	write(value jen.Code) jen.Code
	read() jen.Code
}

// single is the layout of a scalar: one statement each way.
type single struct {
	scalar
}

func (s single) encode(body *jen.Group, value jen.Code) {
	body.Add(s.write(value))
}

func (s single) decode(body *jen.Group, target jen.Code) {
	body.Add(target).Op("=").Add(s.read())
}

// toWriter is a call to a method of the codec.Writer.
func toWriter(method string, args ...jen.Code) *jen.Statement {
	return jen.Id(writer).Dot(method).Call(args...)
}

// fromReader is a call to a method of the codec.Reader.
func fromReader(method string, args ...jen.Code) *jen.Statement {
	return jen.Id(reader).Dot(method).Call(args...)
}
