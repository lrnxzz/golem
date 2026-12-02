package conn

import (
	"cmp"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"sync"
	"text/tabwriter"

	"github.com/lrnxzz/golem/core/packet"
	"github.com/lrnxzz/golem/core/protocol"
)

// A Tracer sees every frame that crosses a connection. Its methods run on the
// goroutine that sent or received. A frame is valid only during the call: a
// tracer that keeps one copies it.
type Tracer interface {
	// Sent is a packet that went to the server.
	Sent(frame *protocol.Frame, sent packet.Packet)

	// Received is a packet that came from the server.
	Received(frame *protocol.Frame, received packet.Packet)

	// Skipped is a frame that came from the server and has no packet
	// registered.
	Skipped(frame *protocol.Frame)
}

// Trace sets what sees the frames of the connection. A connection that is
// traced unpacks every frame, also the ones it would skip, so it is slower.
func (c *Conn) Trace(tracer Tracer) {
	c.tracer = tracer
}

// Print is a Tracer that writes one line for each frame.
func Print(out io.Writer) Tracer {
	return printer{
		out: out,
	}
}

type printer struct {
	out io.Writer
}

func (p printer) Sent(frame *protocol.Frame, sent packet.Packet) {
	p.line("->", frame, fmt.Sprintf("%T", sent))
}

func (p printer) Received(frame *protocol.Frame, received packet.Packet) {
	p.line("<-", frame, fmt.Sprintf("%T", received))
}

func (p printer) Skipped(frame *protocol.Frame) {
	p.line("<-", frame, notRegistered)
}

// line writes a frame: the way it went, where it was, and what it carried.
func (p printer) line(
	arrow string,
	frame *protocol.Frame,
	carried string,
) {
	fmt.Fprintf(
		p.out,
		"%s %s %#02x %s, %d bytes\n",
		arrow,
		frame.State,
		frame.ID,
		carried,
		len(frame.Payload),
	)
}

const (
	// notRegistered stands for the packet of a frame that was skipped.
	notRegistered = "(not registered)"

	// padding is the spaces between the columns of what a Counter prints.
	padding = 2
)

// A Counter is a Tracer that adds up the frames of each packet, and the bytes
// they carried. It shows what a server sends that nobody listens to yet.
type Counter struct {
	mutex  sync.Mutex
	counts map[protocol.Identity]*count
}

// count is what a Counter knows of one packet.
type count struct {
	name string

	frames int
	bytes  int
}

// Count starts a Counter that has seen nothing.
func Count() *Counter {
	return &Counter{
		counts: map[protocol.Identity]*count{},
	}
}

func (c *Counter) Sent(frame *protocol.Frame, sent packet.Packet) {
	c.add(frame, fmt.Sprintf("%T", sent))
}

func (c *Counter) Received(frame *protocol.Frame, received packet.Packet) {
	c.add(frame, fmt.Sprintf("%T", received))
}

func (c *Counter) Skipped(frame *protocol.Frame) {
	c.add(frame, notRegistered)
}

// add counts one more frame of a packet.
func (c *Counter) add(frame *protocol.Frame, name string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	counted, found := c.counts[frame.Identity]
	if !found {
		counted = &count{
			name: name,
		}
		c.counts[frame.Identity] = counted
	}

	counted.frames++
	counted.bytes += len(frame.Payload)
}

// String is one line for each packet, the ones that carried the most first.
func (c *Counter) String() string {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	var out strings.Builder
	table := tabwriter.NewWriter(&out, 0, 0, padding, ' ', 0)

	for _, identity := range slices.SortedFunc(maps.Keys(c.counts), c.heaviest) {
		counted := c.counts[identity]

		fmt.Fprintf(
			table,
			"%s\t%d frames\t%d bytes\t%s\n",
			identity,
			counted.frames,
			counted.bytes,
			counted.name,
		)
	}
	table.Flush()

	return out.String()
}

// heaviest orders two packets by the bytes they carried, the most first.
func (c *Counter) heaviest(a, b protocol.Identity) int {
	return cmp.Or(
		cmp.Compare(c.counts[b].bytes, c.counts[a].bytes),
		cmp.Compare(a.String(), b.String()),
	)
}
