package sample

import (
	"reflect"
	"testing"

	"github.com/lrnxzz/golem/core/packet"
	"github.com/lrnxzz/golem/core/protocol"
)

func _check(t *testing.T, sent packet.Packet) {
	t.Helper()

	frame := packet.Encode(sent)

	received := Packets().New(frame.Identity)
	if received == nil {
		t.Fatalf("no packet declared for %s", frame)
	}
	if err := packet.Decode(frame, received); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(received, sent) {
		t.Errorf("received %+v, sent %+v", received, sent)
	}
}

func TestNumbers(t *testing.T) {
	sent := &Numbers{
		Small: -1,
		Wide:  1,
		Ratio: 0.5,
		Total: 300,

		Level: 2,
		Ready: true,
		Name:  "name",
	}

	_check(t, sent)
}

func TestLists(t *testing.T) {
	sent := &Lists{
		Names: []string{
			"one",
			"two",
		},
		Totals: []int64{
			-1,
			300,
		},
		Points: []Point{
			{
				X: 1,
				Y: -2,
			},
		},

		Blob: []byte("blob"),
	}
	sent.Key[0] = 1

	_check(t, sent)
}

func TestOptionals(t *testing.T) {
	sent := &Optionals{
		Label: new("label"),
		Point: &Point{
			X: 1,
			Y: -2,
		},

		Tail: []byte("tail"),
	}

	_check(t, sent)
}

func TestOptionalsLeftOut(t *testing.T) {
	sent := &Optionals{
		Tail: []byte("tail"),
	}

	_check(t, sent)
}

func TestPacked(t *testing.T) {
	sent := &Packed{
		Cell: Cell{
			Row:    -3,
			Column: 5,
		},
	}

	_check(t, sent)
}

func TestIdentityComesFromTheDirective(t *testing.T) {
	want := protocol.Identity{
		ID: 0x01,

		State: protocol.Play,
		Bound: protocol.Clientbound,
	}

	if got := new(Numbers).Identity(); got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestPacketsHasOnlyWhatWasDeclared(t *testing.T) {
	unknown := protocol.Identity{
		ID: 0x7f,

		State: protocol.Play,
		Bound: protocol.Clientbound,
	}

	if packet := Packets().New(unknown); packet != nil {
		t.Errorf("got %T for %s, want nil", packet, unknown)
	}
}
