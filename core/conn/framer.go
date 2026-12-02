package conn

import (
	"bufio"
	"encoding/binary"
	"io"
	"slices"
	"sync"

	"github.com/lrnxzz/golem/core/codec"
	"github.com/lrnxzz/golem/core/errs"
)

// maxFrame is the longest frame of the protocol: what a VarInt of three bytes
// can count.
const maxFrame = 1<<21 - 1

// A frameReader reads frames off a stream, each one behind its length. One
// goroutine reads at a time.
type frameReader struct {
	stream *bufio.Reader

	// frame is the one that was peeked, held until the next peek starts.
	frame *packedFrame
}

// peek reads the next frame and returns its id.
func (r *frameReader) peek(packing compression) (int32, error) {
	r.release()

	length, err := r.length()
	if err != nil {
		return 0, err
	}

	r.frame = packedFrames.Get().(*packedFrame)
	if err := r.frame.fill(r.stream, length); err != nil {
		return 0, err
	}

	return r.frame.open(packing)
}

// payload unpacks the payload of the frame that was peeked. The bytes are
// valid until the next peek.
func (r *frameReader) payload() ([]byte, error) {
	return r.frame.payload()
}

// length waits for the next frame and reads how long it is. Nothing is taken
// from the pool before the frame starts to arrive.
func (r *frameReader) length() (int, error) {
	length, err := binary.ReadUvarint(r.stream)
	if err != nil {
		return 0, errs.Network.New("the connection ended").Because(err)
	}
	if length > maxFrame {
		return 0, errs.Malformed.Newf("frame of %d bytes is longer than the protocol allows", length)
	}

	return int(length), nil
}

// release gives the frame that was peeked back to the pool.
func (r *frameReader) release() {
	if r.frame == nil {
		return
	}

	packedFrames.Put(r.frame)
	r.frame = nil
}

// A frameWriter writes frames to a stream, each one behind its length. Its
// memory is reused by every frame, so one goroutine writes at a time.
type frameWriter struct {
	stream io.Writer

	// packed is the content the way compression leaves it, and framed is that
	// behind its length: what goes to the stream.
	packed codec.Writer
	framed codec.Writer
}

// write sends content, which is an id and then a payload, as one frame.
func (w *frameWriter) write(content []byte, packing compression) error {
	w.packed.Reset()
	packing.pack(&w.packed, content)

	w.framed.Reset()
	w.framed.Count(len(w.packed.Bytes()))
	w.framed.Raw(w.packed.Bytes())

	if _, err := w.stream.Write(w.framed.Bytes()); err != nil {
		return errs.Network.New("the connection took no frame").Because(err)
	}
	return nil
}

// A packedFrame is a frame as it came off the socket, still packed. It is
// read in two steps, so that a frame nobody wants is never unpacked: open
// gives its id, and payload unpacks what is left of it.
type packedFrame struct {
	// raw is the frame as it came.
	raw []byte

	// content is what follows the id, when the frame came as it is.
	content []byte

	// inflated is what follows the id, when the frame came deflated, and left
	// is how many bytes of it the inflater still has to give.
	inflated []byte
	inflater inflater
	left     int
	deflated bool
}

// packedFrames is the pool every connection shares. One holds a packedFrame
// only while it reads a frame, and has none while it waits for the next, so
// thousands of connections need only a few.
var packedFrames = sync.Pool{
	New: func() any {
		return new(packedFrame)
	},
}

// fill reads the bytes of a frame of a given length off a stream.
func (p *packedFrame) fill(stream io.Reader, length int) error {
	p.raw = sized(p.raw, length)

	if _, err := io.ReadFull(stream, p.raw); err != nil {
		return errs.Network.New("the connection ended inside a frame").Because(err)
	}
	return nil
}

// open unpacks the frame as far as its id, and returns it.
func (p *packedFrame) open(packing compression) (int32, error) {
	data, size, err := packing.unpack(p.raw)
	if err != nil {
		return 0, err
	}

	p.deflated = size > 0
	if p.deflated {
		return p.openDeflated(data, size)
	}

	r := codec.Read(data)
	id := r.Var[int32]()
	p.content = r.Rest()

	return id, r.Err()
}

// openDeflated inflates only the id of a frame. The size the frame declares
// counts its id too, so what is left to inflate is the size less the id.
func (p *packedFrame) openDeflated(data []byte, size int) (int32, error) {
	if err := p.inflater.open(data); err != nil {
		return 0, errs.Malformed.New("frame is not deflated").Because(err)
	}

	id, err := binary.ReadUvarint(&p.inflater)
	if err != nil {
		return 0, errs.Malformed.New("frame is deflated with no id in it").Because(err)
	}
	p.left = size - p.inflater.taken

	return int32(id), nil
}

// payload unpacks what follows the id. The bytes belong to the frame, and are
// reused when it reads the next one.
func (p *packedFrame) payload() ([]byte, error) {
	if !p.deflated {
		return p.content, nil
	}

	p.inflated = sized(p.inflated, p.left)
	if _, err := io.ReadFull(&p.inflater, p.inflated); err != nil {
		return nil, errs.Malformed.New("frame inflates to less than it says").Because(err)
	}
	return p.inflated, nil
}

// sized is a slice with room for exactly size bytes, on the memory it has.
func sized(slice []byte, size int) []byte {
	return slices.Grow(slice[:0], size)[:size]
}
