package main

import (
	"go/ast"
	"strings"
)

const (
	// prefix starts the comment line the generator reads.
	prefix = "//golem:"

	// verbPacket asks for a codec, an id and a place in the table of packets.
	verbPacket = "packet"

	// verbCodec asks only for a codec, for a struct that packets hold.
	verbCodec = "codec"
)

// A directive is the line above a struct that asks for its codec.
//
//	//golem:packet play clientbound 0x01
//	//golem:codec
type directive struct {
	verb string
	args []string
}

// readDirective reads the directive of a doc comment, nil when it has none.
func readDirective(doc *ast.CommentGroup) *directive {
	if doc == nil {
		return nil
	}

	for _, comment := range doc.List {
		line, found := strings.CutPrefix(comment.Text, prefix)
		if !found {
			continue
		}

		verb, rest, _ := strings.Cut(line, " ")
		return &directive{
			verb: verb,
			args: strings.Fields(rest),
		}
	}
	return nil
}
