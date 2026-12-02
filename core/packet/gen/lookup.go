package main

import (
	"cmp"
	"go/constant"
	"go/types"
	"slices"

	"github.com/dave/jennifer/jen"
)

const (
	// exported is the name of the generated function that returns the packets
	// a package declares.
	exported = "Packets"

	// declared is the name of the generated variable that keeps them, so they
	// are registered once.
	declared = "declared"

	// declare is the name of the generated function that registers them.
	declare = "declare"

	// builder is the name of the variable that function fills.
	builder = "packets"
)

// A group is the packets that share a state or a bound.
type group struct {
	constant *types.Const
	packets  []*declaration
}

// lookup writes the function that returns the packets of the package, and
// the one that registers them with one statement for each state.
func lookup(file *jen.File, packets []*declaration) {
	slices.SortStableFunc(packets, func(a, b *declaration) int {
		return cmp.Compare(a.identity.number, b.identity.number)
	})
	states := groupBy(packets, byState)

	file.Comment("Packets is every packet this package declares.")
	file.Func().Id(exported).Params().Op("*").Qual(packetPath, "Packets").Block(
		jen.Return(jen.Id(declared)),
	)

	file.Line()
	file.Var().Id(declared).Op("=").Id(declare).Call()

	file.Line()
	file.Func().Id(declare).Params().Op("*").Qual(packetPath, "Packets").BlockFunc(func(body *jen.Group) {
		body.Id(builder).Op(":=").Qual(packetPath, "Registry").Call()

		for _, state := range states {
			body.Line()
			body.Add(stateStatement(state))
		}

		body.Line()
		body.Return(jen.Id(builder))
	})
}

// stateStatement opens a state and registers its packets, the serverbound
// ones first.
func stateStatement(state group) jen.Code {
	statement := jen.Id(builder).Dot("State").Call(constantOf(state.constant))

	for _, bound := range groupBy(state.packets, byBound) {
		statement.Add(each(bound.packets, bound.registration)...)
	}
	return statement
}

// registration is the link that registers a packet under the bound of the
// group. The method of Packets has the name of the constant.
func (g group) registration(packet *declaration) jen.Code {
	create := jen.Qual(packetPath, "New").Types(jen.Id(packet.name))

	return link(g.constant.Name(), create)
}

// link is one more call of a chain, on a line of its own.
func link(method string, argument jen.Code) jen.Code {
	return jen.Op(".").Line().Id(method).Call(argument)
}

// constantOf refers to a constant of package protocol.
func constantOf(constant *types.Const) jen.Code {
	return jen.Qual(protocolPath, constant.Name())
}

// groupBy splits packets by a constant of their identity, in the order of the
// values of that constant.
func groupBy(packets []*declaration, key func(*identity) *types.Const) []group {
	var groups []group

	for _, packet := range packets {
		constant := key(packet.identity)

		at := slices.IndexFunc(groups, func(g group) bool {
			return g.constant == constant
		})
		if at < 0 {
			at = len(groups)
			groups = append(groups, group{
				constant: constant,
			})
		}

		groups[at].packets = append(groups[at].packets, packet)
	}

	slices.SortFunc(groups, func(a, b group) int {
		return cmp.Compare(valueOf(a.constant), valueOf(b.constant))
	})
	return groups
}

func byBound(i *identity) *types.Const {
	return i.bound
}

func byState(i *identity) *types.Const {
	return i.state
}

// valueOf is the number behind a constant.
func valueOf(c *types.Const) int64 {
	value, _ := constant.Int64Val(c.Val())

	return value
}

// each writes the code of every item of a slice.
func each[T any](items []T, write func(T) jen.Code) []jen.Code {
	code := make([]jen.Code, len(items))
	for i, item := range items {
		code[i] = write(item)
	}
	return code
}
