package main

import "github.com/dave/jennifer/jen"

// A direction is one of the two methods of a codec: what it is called, the
// parameter it takes, and what a layout does inside it.
type direction struct {
	method string

	parameter string
	codec     string

	move func(layout, *jen.Group, jen.Code)
}

var encoding = direction{
	method: methodEncode,

	parameter: writer,
	codec:     "Writer",

	move: layout.encode,
}

var decoding = direction{
	method: methodDecode,

	parameter: reader,
	codec:     "Reader",

	move: layout.decode,
}

// methods writes what a declaration asks for: the id of a packet, and the
// Encode and the Decode that were not written by hand.
func (d *declaration) methods(file *jen.File) {
	if d.identity != nil {
		file.Line()
		file.Add(d.identify())
	}
	if d.handwritten {
		return
	}

	file.Line()
	file.Add(d.method(encoding))

	file.Line()
	file.Add(d.method(decoding))
}

// identify is the method that returns the identity of a packet: its id as the
// directive wrote it, and the constants of its state and its bound.
func (d *declaration) identify() jen.Code {
	self := jen.Op("*").Id(d.name)
	identity := jen.Qual(protocolPath, "Identity")

	fields := jen.Options{
		Open:      "{",
		Close:     "}",
		Separator: ",",
		Multi:     true,
	}
	literal := jen.Add(identity).Custom(
		fields,
		jen.Id("ID").Op(":").Id(d.identity.id),
		jen.Line().Id("State").Op(":").Add(constantOf(d.identity.state)),
		jen.Id("Bound").Op(":").Add(constantOf(d.identity.bound)),
	)

	return jen.Func().Params(self).Id(methodIdentity).Params().Add(identity).Block(
		jen.Return(literal),
	)
}

// method is Encode or Decode: the fields in order, each moved by its layout.
func (d *declaration) method(way direction) jen.Code {
	self := jen.Id(receiver).Op("*").Id(d.name)
	codec := jen.Id(way.parameter).Op("*").Qual(codecPath, way.codec)

	return jen.Func().Params(self).Id(way.method).Params(codec).BlockFunc(func(body *jen.Group) {
		for _, field := range d.fields {
			if field.spaced {
				body.Line()
			}

			value := jen.Id(receiver).Dot(field.name)
			way.move(field.layout, body, value)
		}
	})
}
