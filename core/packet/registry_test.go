package packet

import (
	"testing"

	"github.com/lrnxzz/golem/core/protocol"
)

var pairs = Registry().
	State(protocol.Play).
	Clientbound(New[pair])

func _panic(run func()) (message string) {
	defer func() {
		message, _ = recover().(string)
	}()

	run()
	return ""
}

func TestNewCreatesWhatWasRegistered(t *testing.T) {
	identity := new(pair).Identity()

	if _, isPair := pairs.New(identity).(*pair); !isPair {
		t.Errorf("got %T for %s, want a *pair", pairs.New(identity), identity)
	}
}

func TestNewIsNilForWhatWasNotRegistered(t *testing.T) {
	identities := []protocol.Identity{
		{
			ID: 8,

			State: protocol.Play,
			Bound: protocol.Clientbound,
		},
		{
			ID: 7,

			State: protocol.Login,
			Bound: protocol.Clientbound,
		},
		{
			ID: 7,

			State: protocol.Play,
			Bound: protocol.Serverbound,
		},
	}

	for _, identity := range identities {
		if packet := pairs.New(identity); packet != nil {
			t.Errorf("got %T for %s, want nil", packet, identity)
		}
	}
}

func TestFind(t *testing.T) {
	if _, found := pairs.Find[*pair](); !found {
		t.Error("did not find the pair that was registered")
	}
	if _, found := Registry().Find[*pair](); found {
		t.Error("found a pair where nothing was registered")
	}
}

func TestRegisteringTwicePanics(t *testing.T) {
	const want = "packet: *packet.pair is registered with the identity of *packet.pair"

	got := _panic(func() {
		Registry().
			State(protocol.Play).
			Clientbound(New[pair]).
			Clientbound(New[pair])
	})

	if got != want {
		t.Errorf("panicked with %q, want %q", got, want)
	}
}

func TestRegisteringInAnotherStatePanics(t *testing.T) {
	const want = "packet: *packet.pair is play 0x07, server -> client, and was registered in login as server -> client"

	got := _panic(func() {
		Registry().
			State(protocol.Login).
			Clientbound(New[pair])
	})

	if got != want {
		t.Errorf("panicked with %q, want %q", got, want)
	}
}

func TestRegisteringInAnotherBoundPanics(t *testing.T) {
	const want = "packet: *packet.pair is play 0x07, server -> client, and was registered in play as client -> server"

	got := _panic(func() {
		Registry().
			State(protocol.Play).
			Serverbound(New[pair])
	})

	if got != want {
		t.Errorf("panicked with %q, want %q", got, want)
	}
}

func TestRegisteringWhatIsNotAPacketPanics(t *testing.T) {
	const want = "packet: what was registered in play created no packet"

	got := _panic(func() {
		Registry().
			State(protocol.Play).
			Clientbound(New[int])
	})

	if got != want {
		t.Errorf("panicked with %q, want %q", got, want)
	}
}
