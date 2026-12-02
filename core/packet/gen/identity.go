package main

import (
	"fmt"
	"go/types"
	"strconv"
	"strings"
)

const (
	// stateType is the type of package protocol that names a state.
	stateType = "State"

	// boundType is the type of package protocol that names a bound.
	boundType = "Bound"
)

// An identity is where a packet lives in the protocol.
type identity struct {
	id     string
	number int64

	state *types.Const
	bound *types.Const
}

func (i *identity) String() string {
	state := strings.ToLower(i.state.Name())
	bound := strings.ToLower(i.bound.Name())

	return fmt.Sprintf("%s %s %#02x", state, bound, i.number)
}

// identityOf is the identity a directive asks for, nil when it asks only for
// a codec.
func (g *generator) identityOf(d *directive) (*identity, error) {
	switch d.verb {
	case verbCodec:
		return nil, nil
	case verbPacket:
		return g.packetIdentity(d.args)
	}

	return nil, fmt.Errorf("%s%s is not a directive", prefix, d.verb)
}

// packetIdentity reads the state, the bound and the id of a packet directive.
func (g *generator) packetIdentity(args []string) (*identity, error) {
	if len(args) != 3 {
		return nil, fmt.Errorf("a packet takes a state, a bound and an id")
	}
	stateWord, boundWord, id := args[0], args[1], args[2]

	state, err := g.constant(stateType, stateWord)
	if err != nil {
		return nil, err
	}

	bound, err := g.constant(boundType, boundWord)
	if err != nil {
		return nil, err
	}

	number, err := strconv.ParseInt(id, 0, 32)
	if err != nil {
		return nil, fmt.Errorf("%s is not a packet id", id)
	}

	return &identity{
		id:     id,
		number: number,

		state: state,
		bound: bound,
	}, nil
}

// constant finds the constant of a type of package protocol by its name in
// lowercase, which is how a directive writes it.
func (g *generator) constant(typeName, word string) (*types.Const, error) {
	scope := g.protocol.Types.Scope()

	for _, name := range scope.Names() {
		constant, ok := scope.Lookup(name).(*types.Const)
		if !ok || strings.ToLower(name) != word {
			continue
		}

		named, ok := constant.Type().(*types.Named)
		if ok && named.Obj().Name() == typeName {
			return constant, nil
		}
	}

	wanted := strings.ToLower(typeName)
	return nil, fmt.Errorf("%s is not a %s of the protocol", word, wanted)
}
