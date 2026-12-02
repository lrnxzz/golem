// Package v765 is the packets of protocol 765, the one Minecraft 1.20.4
// speaks.
package v765

import "github.com/lrnxzz/golem/core/packet"

//go:generate go run github.com/lrnxzz/golem/core/packet/gen

// Version is the version of the protocol this package declares.
var Version = packet.Speak(765, "1.20.4", Packets())

// Intent is the state a client asks for in its handshake.
type Intent int32

const (
	IntentStatus Intent = 1
	IntentLogin  Intent = 2
)

// Handshake opens a connection: it names the version the client speaks and
// the state it wants next.
//
//golem:packet handshaking serverbound 0x00
type Handshake struct {
	Version int32 `golem:"var"`

	Address string
	Port    uint16

	Intent Intent `golem:"var"`
}
