package main

import (
	"fmt"
	"go/types"

	"golang.org/x/tools/go/packages"
)

const (
	// protocolPath is the package that declares State, Bound and Frame.
	protocolPath = "github.com/lrnxzz/golem/core/protocol"

	// codecPath is the package that declares Reader and Writer.
	codecPath = "github.com/lrnxzz/golem/core/codec"

	// packetPath is the package that declares Packet and Packets.
	packetPath = "github.com/lrnxzz/golem/core/packet"

	// self is the pattern for the package of the directory itself.
	self = "."
)

// needs is what the generator reads of a package: its syntax and its types.
const needs = packages.NeedName |
	packages.NeedSyntax |
	packages.NeedTypes |
	packages.NeedTypesInfo

// A generator writes the codec of the packets that one package declares.
type generator struct {
	target   *packages.Package
	protocol *packages.Package

	// annotated is the structs of target that carry a directive.
	annotated map[*types.TypeName]bool
}

// loadGenerator loads the package in dir and package protocol.
func loadGenerator(dir string) (*generator, error) {
	target, err := load(dir, self)
	if err != nil {
		return nil, err
	}

	protocol, err := load(dir, protocolPath)
	if err != nil {
		return nil, err
	}

	return &generator{
		target:   target,
		protocol: protocol,

		annotated: map[*types.TypeName]bool{},
	}, nil
}

// load reads the one package that a pattern names, as seen from dir.
func load(dir, pattern string) (*packages.Package, error) {
	config := &packages.Config{
		Mode: needs,
		Dir:  dir,
	}

	found, err := packages.Load(config, pattern)
	if err != nil {
		return nil, err
	}

	if len(found) != 1 || len(found[0].Syntax) == 0 {
		return nil, fmt.Errorf("%s is not a package in %s", pattern, dir)
	}
	return found[0], nil
}
