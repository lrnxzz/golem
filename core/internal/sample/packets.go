// Package sample declares one packet for each layout packet/gen can write.
package sample

import "github.com/lrnxzz/golem/core/codec"

//go:generate go run github.com/lrnxzz/golem/core/packet/gen

// Level is a type defined on an integer.
type Level uint8

// Numbers has every scalar: fixed integers, a float, a VarInt, a bool, a string.
//
//golem:packet play clientbound 0x01
type Numbers struct {
	Small int8
	Wide  uint64
	Ratio float32
	Total int32 `golem:"var"`

	Level Level
	Ready bool
	Name  string
}

// Lists has every sequence: counted lists, a fixed array, counted bytes.
//
//golem:packet play clientbound 0x02
type Lists struct {
	Names  []string
	Totals []int64 `golem:"var"`
	Points []Point

	Key  [16]byte
	Blob []byte
}

// Optionals has fields behind a bool, and bytes that run to the end.
//
//golem:packet play serverbound 0x01
type Optionals struct {
	Label *string
	Point *Point

	Tail []byte `golem:"rest"`
}

// Point is not a packet, only a struct other packets hold.
//
//golem:codec
type Point struct {
	X int32
	Y int32
}

// Packed has a field no tag describes, so it names its own codec.
//
//golem:packet login serverbound 0x00
type Packed struct {
	Cell Cell `golem:"cell"`
}

// Cell is a row and a column packed into one Long: 40 bits and 24.
type Cell struct {
	Row    int64
	Column int32
}

func decodeCell(r *codec.Reader) Cell {
	bits := codec.Unpack(r.Int[uint64]())

	row := bits.Take[int64](40)
	column := bits.Take[int32](24)

	return Cell{
		Row:    row,
		Column: column,
	}
}

func encodeCell(w *codec.Writer, c Cell) {
	var bits codec.Bits

	bits.Put(c.Row, 40)
	bits.Put(c.Column, 24)

	w.Int(bits.Value())
}
