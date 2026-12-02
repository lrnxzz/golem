// Package conn is a connection between a client and a server: frames over a
// socket, read and written in the state the two sides are in.
package conn

import (
	"bufio"
	"context"
	"net"
	"sync"

	"github.com/lrnxzz/golem/core/codec"
	"github.com/lrnxzz/golem/core/errs"
	"github.com/lrnxzz/golem/core/packet"
	"github.com/lrnxzz/golem/core/protocol"
)

// network is the kind of socket the protocol runs on.
const network = "tcp"

// A Conn is one side of a connection. It starts in the handshaking state,
// with no compression. One goroutine receives, and any number may send.
type Conn struct {
	address string

	socket  net.Conn
	reader  frameReader
	writer  frameWriter
	packets *packet.Packets

	// sends is the bound of what this side sends: serverbound for a client.
	sends protocol.Bound

	// tracer sees the frames that cross, and is nil when nobody watches.
	tracer Tracer

	// mutex guards the state and the compression, which change during login
	// while other goroutines may be sending, and keeps two sends apart.
	mutex   sync.Mutex
	state   protocol.State
	packing compression

	// content is the memory of Send, reused by every packet.
	content codec.Writer
}

// Dial connects, as a client, to a server that speaks some packets. The
// context is only for dialing. Whoever dials closes the connection, or hands
// it to Run, which does.
func Dial(
	ctx context.Context,
	address string,
	packets *packet.Packets,
) (*Conn, error) {
	var dialer net.Dialer

	socket, err := dialer.DialContext(ctx, network, address)
	if err != nil {
		return nil, errs.Network.Newf("no connection to %s", address).Because(err)
	}

	c := open(socket, packets, protocol.Serverbound)
	c.address = address

	return c, nil
}

// pipeAddress is the address of the client of a Pipe, which dialed nothing.
const pipeAddress = "pipe:0"

// Pipe is a client and a server joined in memory, with no socket between
// them. It is how a test plays the other side of a connection.
func Pipe(packets *packet.Packets) (client, server *Conn) {
	near, far := net.Pipe()

	client = open(near, packets, protocol.Serverbound)
	client.address = pipeAddress

	server = open(far, packets, protocol.Clientbound)

	return client, server
}

// open is a connection over a socket, for the side that sends a bound.
func open(
	socket net.Conn,
	packets *packet.Packets,
	sends protocol.Bound,
) *Conn {
	return &Conn{
		socket: socket,
		reader: frameReader{
			stream: bufio.NewReader(socket),
		},
		writer: frameWriter{
			stream: socket,
		},
		packets: packets,

		sends: sends,
	}
}

// Close ends the connection. Whatever was waiting on it returns.
func (c *Conn) Close() error {
	return c.socket.Close()
}

// closeWith closes the connection when ctx ends. The function it returns
// undoes that, and has to be called so that the context forgets the
// connection.
func (c *Conn) closeWith(ctx context.Context) (forget func() bool) {
	return context.AfterFunc(ctx, func() {
		c.socket.Close()
	})
}

// ended is why a call that waited on the connection returned: the context,
// when it was the context that closed the connection, and the failure itself
// otherwise.
func ended(ctx context.Context, failure error) error {
	if ctx.Err() == nil {
		return failure
	}
	return errs.Closed.New("its context ended").Because(context.Cause(ctx))
}

// Address is the address that was dialed, which a handshake repeats.
func (c *Conn) Address() string {
	return c.address
}

// State moves the connection to another state, where ids mean other packets.
func (c *Conn) State(state protocol.State) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.state = state
}

// Compress sets the size from which frames are deflated. A negative threshold
// turns compression off, which is what the protocol means by it.
func (c *Conn) Compress(threshold int32) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.packing = compression{
		on:        threshold >= 0,
		threshold: int(threshold),
	}
}

// mode is the state and the compression the connection is in right now.
func (c *Conn) mode() (protocol.State, compression) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	return c.state, c.packing
}

// Send writes a packet. It has to be one this side sends, in the state the
// connection is in.
func (c *Conn) Send(p packet.Packet) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	identity := p.Identity()
	if identity.State != c.state || identity.Bound != c.sends {
		return errs.Unexpected.Newf("it is %s, and the connection is in %s", identity, c.state).Into(p)
	}

	c.content.Reset()
	c.content.Var(identity.ID)
	p.Encode(&c.content)

	if err := c.writer.write(c.content.Bytes(), c.packing); err != nil {
		return err
	}
	if c.tracer != nil {
		c.tracer.Sent(packet.Encode(p), p)
	}

	return nil
}

// Receive returns the next packet that is registered, and skips the frames
// of the ones that are not. If ctx ends first the connection is
// closed, since a frame may have been read by half.
func (c *Conn) Receive(ctx context.Context) (packet.Packet, error) {
	forget := c.closeWith(ctx)
	defer forget()

	received, err := c.next()
	if err != nil {
		return nil, ended(ctx, err)
	}
	return received, nil
}

// Run receives packets and gives each to its listener, until ctx ends, the
// connection ends or a listener fails. The connection is closed when Run
// returns, whatever the reason.
func (c *Conn) Run(ctx context.Context, listeners *packet.Listeners) error {
	forget := c.closeWith(ctx)
	defer forget()
	defer c.Close()

	for {
		received, err := c.next()
		if err != nil {
			return ended(ctx, err)
		}

		if err := listeners.Notify(received); err != nil {
			return err
		}
	}
}

// next reads frames until one carries a packet that is registered.
func (c *Conn) next() (packet.Packet, error) {
	for {
		received, err := c.receive()
		if err != nil {
			return nil, err
		}
		if received != nil {
			return received, nil
		}
	}
}

// receive reads the next frame. Its packet is nil when none is registered
// for it, and then the frame is skipped. What reading the frame took from the
// pool goes back before receive returns.
func (c *Conn) receive() (packet.Packet, error) {
	defer c.reader.release()

	state, packing := c.mode()

	id, err := c.reader.peek(packing)
	if err != nil {
		return nil, err
	}

	identity := protocol.Identity{
		ID: id,

		State: state,
		Bound: c.sends.Opposite(),
	}

	received := c.packets.New(identity)
	if received == nil {
		return nil, c.skipped(identity)
	}

	if err := c.decode(received); err != nil {
		return nil, err
	}
	return received, nil
}

// decode fills a packet from the frame that was peeked.
func (c *Conn) decode(received packet.Packet) error {
	payload, err := c.reader.payload()
	if err != nil {
		return err
	}

	frame := protocol.Frame{
		Identity: received.Identity(),

		Payload: payload,
	}
	if err := packet.Decode(&frame, received); err != nil {
		return err
	}

	if c.tracer != nil {
		c.tracer.Received(&frame, received)
	}
	return nil
}

// skipped shows the tracer a frame no packet is registered for. Only a
// connection that is traced unpacks such a frame.
func (c *Conn) skipped(identity protocol.Identity) error {
	if c.tracer == nil {
		return nil
	}

	payload, err := c.reader.payload()
	if err != nil {
		return err
	}

	c.tracer.Skipped(&protocol.Frame{
		Identity: identity,

		Payload: payload,
	})
	return nil
}
