package packet

import (
	"testing"

	"github.com/lrnxzz/golem/core/protocol"
)

func _ignore(*pair) error {
	return nil
}

func TestNotifyGivesAPacketToItsListener(t *testing.T) {
	var heard *pair
	listeners := Listen(pairs)

	listeners.State(protocol.Play).
		On(func(p *pair) error {
			heard = p
			return nil
		})

	received := &pair{
		left:  1,
		right: 2,
	}

	if err := listeners.Notify(received); err != nil {
		t.Fatal(err)
	}
	if heard != received {
		t.Errorf("heard %+v, want the packet that was received", heard)
	}
}

func TestNotifyIgnoresAPacketWithNoListener(t *testing.T) {
	listeners := Listen(pairs)

	if err := listeners.Notify(new(pair)); err != nil {
		t.Errorf("err = %v, want nothing to happen", err)
	}
}

func TestListeningInAnotherStatePanics(t *testing.T) {
	const want = "packet: *packet.pair is play 0x07, server -> client, and its listener is under login"

	got := _panic(func() {
		Listen(pairs).
			State(protocol.Login).
			On(_ignore)
	})

	if got != want {
		t.Errorf("panicked with %q, want %q", got, want)
	}
}

func TestListeningTwicePanics(t *testing.T) {
	const want = "packet: *packet.pair has two listeners"

	got := _panic(func() {
		Listen(pairs).
			State(protocol.Play).
			On(_ignore).
			On(_ignore)
	})

	if got != want {
		t.Errorf("panicked with %q, want %q", got, want)
	}
}

func TestListeningToWhatIsNotRegisteredPanics(t *testing.T) {
	const want = "packet: *packet.pair has a listener and is not registered"

	got := _panic(func() {
		Listen(Registry()).
			On(_ignore)
	})

	if got != want {
		t.Errorf("panicked with %q, want %q", got, want)
	}
}
