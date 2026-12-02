package errs

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/lrnxzz/golem/core/protocol"
)

type pair struct{}

func _frame(payload string) *protocol.Frame {
	return &protocol.Frame{
		ID: 7,

		State: protocol.Play,
		Bound: protocol.Clientbound,

		Payload: []byte(payload),
	}
}

func TestIs(t *testing.T) {
	err := Disconnected.New("closed").Because(io.EOF)

	if !errors.Is(err, Disconnected) || !errors.Is(err, io.EOF) {
		t.Errorf("%v is not both Disconnected and io.EOF", err)
	}
	if errors.Is(err, Malformed) {
		t.Errorf("%v is Malformed", err)
	}
}

func TestChainFillsTheError(t *testing.T) {
	frame := _frame("\x00\x01\x00")
	packet := new(pair)

	err := Malformed.New("short").In(frame).Into(packet).At(2)

	if err.Code() != Malformed || err.Message() != "short" {
		t.Errorf("got %s %q, want malformed and short", err.Code(), err.Message())
	}
	if err.Frame().String() != frame.String() || err.Packet() != packet || err.Offset() != 2 {
		t.Errorf("got %v, %v and byte %d", err.Frame(), err.Packet(), err.Offset())
	}
}

func TestError(t *testing.T) {
	const want = "golem: malformed: *errs.pair: short: EOF"

	err := Malformed.New("short").Into(new(pair)).Because(io.EOF)

	if got := err.Error(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestInspect(t *testing.T) {
	const want = `malformed: short
  packet  *errs.pair
  frame   play 0x07, server -> client, 3 bytes
  offset  byte 2

  0000  00 01 00
              ^^
`
	err := Malformed.New("short").In(_frame("\x00\x01\x00")).Into(new(pair)).At(2)

	if got := err.Inspect(); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestInspectWithoutFrame(t *testing.T) {
	const want = "disconnected: closed\n"

	err := Disconnected.New("closed")

	if got := err.Inspect(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestDumpShowsTheRowsAroundTheMark(t *testing.T) {
	const want = `  0000  00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00
  0010  00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00
                 ^^
  0020  00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00
`
	err := Malformed.New("short").In(_frame(string(make([]byte, 64)))).At(19)

	if got := err.Inspect(); !strings.HasSuffix(got, want) {
		t.Errorf("got:\n%s\nwant it to end with:\n%s", got, want)
	}
}
