// Package packet is the messages of the protocol: what one is, how a version
// registers its own, and how they go in and out of a frame.
package packet

import (
	"errors"

	"github.com/lrnxzz/golem/core/codec"
	"github.com/lrnxzz/golem/core/errs"
	"github.com/lrnxzz/golem/core/protocol"
)

// A Packet is one message of the protocol. It knows which one it is, and how
// its fields go in and out of a payload. Its methods are written by
// packet/gen.
type Packet interface {
	Identity() protocol.Identity

	Encode(w *codec.Writer)
	// Decode fills a zero packet and leaves any failure in the reader.
	Decode(r *codec.Reader)
}

// New is a new T as a Packet, nil when a pointer to T is not one. Packets
// takes it as what creates a packet: New[T].
func New[T any]() Packet {
	packet, _ := any(new(T)).(Packet)

	return packet
}

// Encode is the frame of a packet: its identity and its payload.
func Encode(p Packet) *protocol.Frame {
	var w codec.Writer
	p.Encode(&w)

	return &protocol.Frame{
		Identity: p.Identity(),

		Payload: w.Bytes(),
	}
}

// Decode fills p from the frame, which p must consume to the last byte.
func Decode(frame *protocol.Frame, p Packet) error {
	r := codec.Read(frame.Payload)
	p.Decode(r)

	failure, failed := errors.AsType[*errs.Error](r.Done())
	if !failed {
		return nil
	}
	return failure.In(frame).Into(p)
}
