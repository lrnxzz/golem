package packet

import (
	"fmt"

	"github.com/lrnxzz/golem/core/protocol"
)

// Listeners is what to do with each packet the other side sends. It is filled
// by chaining, one state after the other, like Packets.
type Listeners struct {
	packets *Packets

	state     protocol.State
	listeners map[protocol.Identity]func(Packet) error
}

// Listen starts the listeners of some packets.
func Listen(packets *Packets) *Listeners {
	return &Listeners{
		packets:   packets,
		listeners: map[protocol.Identity]func(Packet) error{},
	}
}

// State sets the state of the packets listened to after it.
func (l *Listeners) State(state protocol.State) *Listeners {
	l.state = state
	return l
}

// On sets what listens to a packet of the state. A packet that is not
// registered, that belongs to another state, or that already has a listener,
// is a mistake in the program, so it panics.
func (l *Listeners) On[P Packet](listen func(P) error) *Listeners {
	registered, found := l.packets.Find[P]()
	if !found {
		panic(fmt.Sprintf("packet: %T has a listener and is not registered", registered))
	}

	identity := registered.Identity()
	if identity.State != l.state {
		panic(fmt.Sprintf("packet: %T is %s, and its listener is under %s", registered, identity, l.state))
	}
	if _, taken := l.listeners[identity]; taken {
		panic(fmt.Sprintf("packet: %T has two listeners", registered))
	}

	l.listeners[identity] = func(received Packet) error {
		return listen(received.(P))
	}
	return l
}

// Notify gives a packet that was received to its listener, when it has one.
func (l *Listeners) Notify(received Packet) error {
	listen, listening := l.listeners[received.Identity()]
	if !listening {
		return nil
	}
	return listen(received)
}
