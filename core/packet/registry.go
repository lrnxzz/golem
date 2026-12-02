package packet

import (
	"fmt"

	"github.com/lrnxzz/golem/core/protocol"
)

// Packets is the packets a version of the game speaks. It is filled by
// chaining, one state after the other.
type Packets struct {
	state   protocol.State
	packets map[protocol.Identity]func() Packet
}

// Registry starts with no packet in it.
func Registry() *Packets {
	return &Packets{
		packets: map[protocol.Identity]func() Packet{},
	}
}

// State sets the state of the packets registered after it.
func (p *Packets) State(state protocol.State) *Packets {
	p.state = state
	return p
}

// Serverbound registers a packet the client sends, by what creates it.
func (p *Packets) Serverbound(create func() Packet) *Packets {
	return p.register(protocol.Serverbound, create)
}

// Clientbound registers a packet the server sends, by what creates it.
func (p *Packets) Clientbound(create func() Packet) *Packets {
	return p.register(protocol.Clientbound, create)
}

// register stores what creates a packet under its identity, which has to be
// of the state and the bound it is registered in. Packets are registered
// once, when the program starts, so a mistake panics.
func (p *Packets) register(bound protocol.Bound, create func() Packet) *Packets {
	packet := create()
	if packet == nil {
		panic(fmt.Sprintf("packet: what was registered in %s created no packet", p.state))
	}

	identity := packet.Identity()
	if identity.State != p.state || identity.Bound != bound {
		panic(fmt.Sprintf("packet: %T is %s, and was registered in %s as %s", packet, identity, p.state, bound))
	}
	if existing, ok := p.packets[identity]; ok {
		panic(fmt.Sprintf("packet: %T is registered with the identity of %T", packet, existing()))
	}
	p.packets[identity] = create

	return p
}

// Find returns an empty packet of type P, when one is registered.
func (p *Packets) Find[P Packet]() (packet P, found bool) {
	for _, create := range p.packets {
		packet, found = create().(P)
		if found {
			return packet, true
		}
	}

	return packet, false
}

// New returns an empty packet for an identity, nil when none is registered.
func (p *Packets) New(identity protocol.Identity) Packet {
	create, registered := p.packets[identity]
	if !registered {
		return nil
	}
	return create()
}
