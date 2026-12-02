// Package protocol is the vocabulary of a connection: its states, its two
// sides, what tells one packet from another, and the frame a packet travels in.
package protocol

import "fmt"

// State is the phase of a connection. A packet id only has meaning inside one.
type State uint8

const (
	Handshaking State = iota
	Status
	Login
	Configuration
	Play
)

var states = map[State]string{
	Handshaking:   "handshaking",
	Status:        "status",
	Login:         "login",
	Configuration: "configuration",
	Play:          "play",
}

func (s State) String() string {
	if name, ok := states[s]; ok {
		return name
	}
	return fmt.Sprintf("state(%d)", uint8(s))
}

// Bound is the side a packet travels to.
type Bound uint8

const (
	Serverbound Bound = iota
	Clientbound
)

var bounds = map[Bound]string{
	Serverbound: "client -> server",
	Clientbound: "server -> client",
}

func (b Bound) String() string {
	if route, ok := bounds[b]; ok {
		return route
	}
	return fmt.Sprintf("bound(%d)", uint8(b))
}

// Opposite is the other side: what one side sends, the other receives.
func (b Bound) Opposite() Bound {
	if b == Serverbound {
		return Clientbound
	}
	return Serverbound
}

// An Identity is what tells one packet from another. An id alone is not
// enough: the same number is a different packet in each state and each bound.
type Identity struct {
	ID int32

	State State
	Bound Bound
}

func (i Identity) String() string {
	return fmt.Sprintf("%s %#02x, %s", i.State, i.ID, i.Bound)
}

// A Frame is one packet in transit: which packet it is, and its bytes.
type Frame struct {
	Identity

	Payload []byte
}

func (f *Frame) String() string {
	return fmt.Sprintf("%s, %d bytes", f.Identity, len(f.Payload))
}
