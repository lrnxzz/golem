package conn

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"

	"github.com/lrnxzz/golem/core/codec"
	"github.com/lrnxzz/golem/core/errs"
	"github.com/lrnxzz/golem/core/packet"
	"github.com/lrnxzz/golem/core/protocol"
)

type request struct {
	number uint16
}

func (p *request) Identity() protocol.Identity {
	return protocol.Identity{
		ID: 3,

		State: protocol.Handshaking,
		Bound: protocol.Serverbound,
	}
}

func (p *request) Encode(w *codec.Writer) {
	w.Int(p.number)
}

func (p *request) Decode(r *codec.Reader) {
	p.number = r.Int[uint16]()
}

type pair struct {
	left  uint16
	right uint16
}

func (p *pair) Identity() protocol.Identity {
	return protocol.Identity{
		ID: 7,

		State: protocol.Handshaking,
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

type stray struct{}

func (p *stray) Identity() protocol.Identity {
	return protocol.Identity{
		ID: 9,

		State: protocol.Handshaking,
		Bound: protocol.Clientbound,
	}
}

func (p *stray) Encode(*codec.Writer) {}

func (p *stray) Decode(*codec.Reader) {}

var pairs = packet.Registry().
	Serverbound(packet.New[request]).
	Clientbound(packet.New[pair])

var strays = packet.Registry().
	Serverbound(packet.New[request]).
	Clientbound(packet.New[pair]).
	Clientbound(packet.New[stray])

var answer = &pair{
	left:  1,
	right: 2,
}

var errStop = errors.New("stop")

func _connect(t *testing.T) (client, server *Conn) {
	t.Helper()

	near, far := net.Pipe()

	client = open(near, pairs, protocol.Serverbound)
	server = open(far, strays, protocol.Clientbound)

	t.Cleanup(func() {
		client.Close()
		server.Close()
	})

	return client, server
}

func _receive[P packet.Packet](t *testing.T, c *Conn) P {
	t.Helper()

	received, err := c.Receive(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	expected, isExpected := received.(P)
	if !isExpected {
		t.Fatalf("received a %T", received)
	}
	return expected
}

func TestPipe(t *testing.T) {
	client, server := Pipe(pairs)
	defer client.Close()
	defer server.Close()

	go server.Send(answer)

	if got := _receive[*pair](t, client); *got != *answer {
		t.Errorf("the client received %+v, want %+v", got, answer)
	}
}

func TestSend(t *testing.T) {
	client, server := _connect(t)

	go client.Send(&request{
		number: 258,
	})

	if got := _receive[*request](t, server); got.number != 258 {
		t.Errorf("the server received a request of %d, want 258", got.number)
	}
}

func TestSendRefusesAPacketOfTheOtherSide(t *testing.T) {
	client, _ := _connect(t)

	err := client.Send(answer)

	if !errors.Is(err, errs.Unexpected) {
		t.Errorf("err = %v, want an Unexpected Error", err)
	}
}

func TestSendRefusesAPacketOfAnotherState(t *testing.T) {
	client, _ := _connect(t)
	client.State(protocol.Play)

	err := client.Send(new(request))

	if !errors.Is(err, errs.Unexpected) {
		t.Errorf("err = %v, want an Unexpected Error", err)
	}
}

func TestSendFromManyGoroutines(t *testing.T) {
	const senders = 50

	client, server := _connect(t)
	for range senders {
		go client.Send(new(request))
	}

	for range senders {
		_receive[*request](t, server)
	}
}

func TestReceiveSkipsWhatIsNotRegistered(t *testing.T) {
	client, server := _connect(t)

	go func() {
		server.Send(new(stray))
		server.Send(answer)
	}()

	if got := _receive[*pair](t, client); *got != *answer {
		t.Errorf("received %+v, want %+v", got, answer)
	}
}

func TestReceiveEndsWithItsContext(t *testing.T) {
	client, _ := _connect(t)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := client.Receive(ctx)

	if !errors.Is(err, errs.Closed) || !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want a Closed Error over a canceled context", err)
	}
}

func TestDial(t *testing.T) {
	listener, err := net.Listen(network, "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	address := listener.Addr().String()

	client, err := Dial(t.Context(), address, pairs)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	if client.Address() != address {
		t.Errorf("dialed %s, want %s", client.Address(), address)
	}
}

func TestDialFailsWithItsContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := Dial(ctx, "127.0.0.1:1", pairs)

	if !errors.Is(err, errs.Network) || !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want a Network Error over a canceled context", err)
	}
}

func TestRunGivesAPacketToItsListener(t *testing.T) {
	client, server := _connect(t)

	var heard *pair
	listeners := packet.Listen(pairs).On(func(p *pair) error {
		heard = p
		return errStop
	})

	go server.Send(answer)

	if err := client.Run(t.Context(), listeners); !errors.Is(err, errStop) {
		t.Fatalf("err = %v, want the error of the listener", err)
	}
	if heard == nil || *heard != *answer {
		t.Errorf("heard %+v, want %+v", heard, answer)
	}
}

func TestRunLeavesTheConnectionClosed(t *testing.T) {
	client, server := _connect(t)
	listeners := packet.Listen(pairs).On(func(*pair) error {
		return errStop
	})

	go server.Send(answer)
	client.Run(t.Context(), listeners)

	if _, err := server.Receive(t.Context()); !errors.Is(err, errs.Network) {
		t.Errorf("the server received with %v, want the connection to be over", err)
	}
}

func TestRunEndsWithItsContext(t *testing.T) {
	client, _ := _connect(t)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	err := client.Run(ctx, packet.Listen(pairs))

	if !errors.Is(err, errs.Closed) || !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want a Closed Error over a canceled context", err)
	}
}

func TestCounterAddsUpWhatCrosses(t *testing.T) {
	const want = `handshaking 0x07, server -> client  2 frames  8 bytes  *conn.pair
handshaking 0x03, client -> server  1 frames  2 bytes  *conn.request
handshaking 0x09, server -> client  1 frames  0 bytes  (not registered)
`
	client, server := _connect(t)

	counter := Count()
	client.Trace(counter)

	go func() {
		server.Receive(t.Context())

		server.Send(new(stray))
		server.Send(answer)
		server.Send(answer)
	}()

	client.Send(new(request))
	_receive[*pair](t, client)
	_receive[*pair](t, client)

	if got := counter.String(); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestPrintWritesWhatCrosses(t *testing.T) {
	const want = `-> handshaking 0x03 *conn.request, 2 bytes
<- handshaking 0x09 (not registered), 0 bytes
<- handshaking 0x07 *conn.pair, 4 bytes
`
	client, server := _connect(t)

	var out strings.Builder
	client.Trace(Print(&out))

	go func() {
		server.Receive(t.Context())

		server.Send(new(stray))
		server.Send(answer)
	}()

	client.Send(new(request))
	_receive[*pair](t, client)

	if got := out.String(); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}
