// Package errs is the errors of the protocol: what failed and where.
package errs

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/lrnxzz/golem/core/protocol"
)

// Code is what failed, and the target errors.Is asks for.
type Code string

const (
	// Malformed is bytes that do not follow the layout of their packet.
	Malformed Code = "malformed"

	// Disconnected is the server ending the connection, with its reason.
	Disconnected Code = "disconnected"

	// Network is the socket failing under the connection.
	Network Code = "network"

	// Unexpected is a packet outside the state or the side it belongs to.
	Unexpected Code = "unexpected"

	// Closed is this side ending the connection, by its context or by Close.
	Closed Code = "closed"
)

func (c Code) Error() string {
	return string(c)
}

// New starts an Error of this code.
func (c Code) New(message string) *Error {
	return &Error{
		code:    c,
		message: message,
	}
}

// Newf is New with a formatted message.
func (c Code) Newf(format string, args ...any) *Error {
	return c.New(fmt.Sprintf(format, args...))
}

// An Error is a failure and the place in the protocol where it happened. It
// starts from a Code and is filled in by chaining.
type Error struct {
	code    Code
	message string
	cause   error

	frame  *protocol.Frame
	packet any

	offset int
}

// In sets the frame that was crossing. The error keeps a copy of it, since a
// connection reuses the bytes of a frame once it is read.
func (e *Error) In(frame *protocol.Frame) *Error {
	e.frame = &protocol.Frame{
		Identity: frame.Identity,

		Payload: bytes.Clone(frame.Payload),
	}
	return e
}

// Into sets the packet the frame was decoded into.
func (e *Error) Into(packet any) *Error {
	e.packet = packet
	return e
}

// At sets the byte of the payload where reading stopped.
func (e *Error) At(offset int) *Error {
	e.offset = offset
	return e
}

// Because sets the error underneath.
func (e *Error) Because(cause error) *Error {
	e.cause = cause
	return e
}

// Code is what failed.
func (e *Error) Code() Code {
	return e.code
}

// Message is the failure in words, or the reason the server gave.
func (e *Error) Message() string {
	return e.message
}

// Frame is the frame that was crossing, nil when there was none.
func (e *Error) Frame() *protocol.Frame {
	return e.frame
}

// Packet is the packet the frame was decoded into, nil when there was none.
func (e *Error) Packet() any {
	return e.packet
}

// Offset is the byte of the payload where reading stopped.
func (e *Error) Offset() int {
	return e.offset
}

func (e *Error) Error() string {
	var b strings.Builder

	fmt.Fprintf(&b, "golem: %s: ", e.code)
	if e.packet != nil {
		fmt.Fprintf(&b, "%T: ", e.packet)
	}
	b.WriteString(e.message)
	if e.cause != nil {
		fmt.Fprintf(&b, ": %v", e.cause)
	}

	return b.String()
}

func (e *Error) Unwrap() error {
	return e.cause
}

// Is makes errors.Is(err, Malformed) true for a Malformed Error.
func (e *Error) Is(target error) bool {
	return target == e.code
}

// Inspect is the failure in full: its packet, its frame and the bytes at fault.
func (e *Error) Inspect() string {
	var b strings.Builder

	fmt.Fprintf(&b, "%s: %s\n", e.code, e.message)
	if e.cause != nil {
		fmt.Fprintf(&b, "  cause   %v\n", e.cause)
	}
	if e.packet != nil {
		fmt.Fprintf(&b, "  packet  %T\n", e.packet)
	}
	if e.frame == nil {
		return b.String()
	}

	fmt.Fprintf(&b, "  frame   %s\n", e.frame)
	if e.code == Malformed {
		fmt.Fprintf(&b, "  offset  byte %d\n\n", e.offset)
		dump(&b, e.frame.Payload, e.offset)
	}

	return b.String()
}
