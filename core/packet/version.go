package packet

import "fmt"

// A Version is one version of the protocol: its number, the game that speaks
// it, and its packets.
type Version struct {
	// Number is what a client announces in its handshake.
	Number int32

	// Name is the version of the game, like 1.20.4.
	Name string

	packets *Packets
}

// Speak is the version of a number and a game, which speaks some packets.
func Speak(
	number int32,
	name string,
	packets *Packets,
) *Version {
	return &Version{
		Number: number,
		Name:   name,

		packets: packets,
	}
}

// Packets is every packet the version speaks.
func (v *Version) Packets() *Packets {
	return v.packets
}

func (v *Version) String() string {
	return fmt.Sprintf("%d (%s)", v.Number, v.Name)
}
