package packet

import (
	"errors"
	"testing"

	"github.com/lrnxzz/golem/core/codec"
	"github.com/lrnxzz/golem/core/errs"
	"github.com/lrnxzz/golem/core/protocol"
)

type pair struct {
	left  uint16
	right uint16
}

func (p *pair) Identity() protocol.Identity {
	return protocol.Identity{
		ID: 7,

		State: protocol.Play,
		Bound: protocol.Clientbound,
	}
}

func (p *pair) Encode(w *codec.Writer) {
	w.Int(p.left)
	w.Int(p.right)
}

func (p *pair) Decode(r *codec.Reader) {
	p.left = r.Int[uint16]()
	p.right = r.Int[uint16]()
}

func _frame(payload string) *protocol.Frame {
	return &protocol.Frame{
		Identity: new(pair).Identity(),

		Payload: []byte(payload),
	}
}

func TestNew(t *testing.T) {
	if _, isPair := New[pair]().(*pair); !isPair {
		t.Errorf("New[pair] is %T, want a *pair", New[pair]())
	}
	if packet := New[int](); packet != nil {
		t.Errorf("New[int] is %T, want nil", packet)
	}
}

func TestEncode(t *testing.T) {
	sent := &pair{
		left:  1,
		right: 2,
	}

	frame := Encode(sent)

	if frame.Identity != sent.Identity() || string(frame.Payload) != "\x00\x01\x00\x02" {
		t.Errorf("encoded %s with payload % x", frame.Identity, frame.Payload)
	}
}

func TestDecode(t *testing.T) {
	var p pair

	if err := Decode(_frame("\x00\x01\x00\x02"), &p); err != nil {
		t.Fatal(err)
	}
	if p.left != 1 || p.right != 2 {
		t.Errorf("decoded %+v, want 1 and 2", p)
	}
}

func TestDecodeShortPayload(t *testing.T) {
	const want = `malformed: value needs 2 bytes and the payload has 1 left
  packet  *packet.pair
  frame   play 0x07, server -> client, 3 bytes
  offset  byte 2

  0000  00 01 00
              ^^
`
	err := Decode(_frame("\x00\x01\x00"), new(pair))

	e, ok := errors.AsType[*errs.Error](err)
	if !ok || !errors.Is(err, errs.Malformed) {
		t.Fatalf("err = %v, want a Malformed Error", err)
	}
	if got := e.Inspect(); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestDecodeLongPayload(t *testing.T) {
	err := Decode(_frame("\x00\x01\x00\x02\x03"), new(pair))

	if !errors.Is(err, errs.Malformed) {
		t.Errorf("err = %v, want a Malformed Error", err)
	}
}
