package conn

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/lrnxzz/golem/core/codec"
	"github.com/lrnxzz/golem/core/errs"
)

var deflating = compression{
	on: true,
}

type framer struct {
	reader  frameReader
	writer  frameWriter
	packing compression
}

func _framer(stream io.ReadWriter, packing compression) *framer {
	return &framer{
		reader: frameReader{
			stream: bufio.NewReader(stream),
		},
		writer: frameWriter{
			stream: stream,
		},
		packing: packing,
	}
}

func (f *framer) write(id int32, payload string) error {
	var content codec.Writer
	content.Var(id)
	content.Raw([]byte(payload))

	return f.writer.write(content.Bytes(), f.packing)
}

func (f *framer) read() (id int32, payload string, err error) {
	id, err = f.reader.peek(f.packing)
	if err != nil {
		return 0, "", err
	}

	content, err := f.reader.payload()
	return id, string(content), err
}

func _packed(c compression, content string) []byte {
	var out codec.Writer
	c.pack(&out, []byte(content))

	return out.Bytes()
}

func TestFrameGoesBehindItsLength(t *testing.T) {
	const want = "\x03\x07\x01\x02"

	var stream bytes.Buffer
	f := _framer(&stream, compression{})

	if err := f.write(7, "\x01\x02"); err != nil {
		t.Fatal(err)
	}
	if got := stream.String(); got != want {
		t.Errorf("wrote % x, want % x", got, want)
	}
}

func TestFrameComesBack(t *testing.T) {
	var stream bytes.Buffer
	f := _framer(&stream, compression{})

	f.write(7, "\x01\x02")
	id, payload, err := f.read()

	if err != nil || id != 7 || payload != "\x01\x02" {
		t.Errorf("read id %d and payload % x with %v", id, payload, err)
	}
}

func TestFrameComesBackDeflated(t *testing.T) {
	var stream bytes.Buffer
	f := _framer(&stream, deflating)

	f.write(7, "\x01\x02")
	id, payload, err := f.read()

	if err != nil || id != 7 || payload != "\x01\x02" {
		t.Errorf("read id %d and payload % x with %v", id, payload, err)
	}
}

func TestPeekLeavesTheNextFrameInPlace(t *testing.T) {
	var stream bytes.Buffer
	f := _framer(&stream, deflating)

	f.write(9, strings.Repeat("skipped", 100))
	f.write(7, "\x01\x02")

	skipped, err := f.reader.peek(f.packing)
	if err != nil || skipped != 9 {
		t.Fatalf("peeked id %d with %v, want 9", skipped, err)
	}

	id, payload, err := f.read()

	if err != nil || id != 7 || payload != "\x01\x02" {
		t.Errorf("after a frame that was only peeked, read id %d and payload % x with %v", id, payload, err)
	}
}

func TestFrameLongerThanTheProtocolAllows(t *testing.T) {
	f := _framer(bytes.NewBufferString("\xff\xff\xff\x7f"), compression{})

	_, _, err := f.read()

	if !errors.Is(err, errs.Malformed) {
		t.Errorf("err = %v, want a Malformed Error", err)
	}
}

func TestFrameCutShort(t *testing.T) {
	f := _framer(bytes.NewBufferString("\x05\x07"), compression{})

	_, _, err := f.read()

	if !errors.Is(err, errs.Network) || !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("err = %v, want a Network Error over an unexpected EOF", err)
	}
}

func TestCompressionOffPacksNothing(t *testing.T) {
	var off compression

	if got := _packed(off, "abc"); string(got) != "abc" {
		t.Errorf("packed % x, want the content as it is", got)
	}
}

func TestCompressionUnderTheThresholdGoesAsItIs(t *testing.T) {
	const want = "\x00abc"

	c := compression{
		on:        true,
		threshold: 100,
	}

	if got := _packed(c, "abc"); string(got) != want {
		t.Errorf("packed % x, want % x", got, want)
	}
}

func TestCompressionFromTheThresholdDeflates(t *testing.T) {
	content := strings.Repeat("abc", 100)
	c := compression{
		on:        true,
		threshold: 100,
	}

	packed := _packed(c, content)
	if len(packed) >= len(content) {
		t.Fatalf("packed %d bytes into %d", len(content), len(packed))
	}

	data, size, err := c.unpack(packed)
	if err != nil || size != len(content) {
		t.Fatalf("unpacked a size of %d with %v, want %d", size, err, len(content))
	}

	var back inflater
	if err := back.open(data); err != nil {
		t.Fatal(err)
	}

	inflated, err := io.ReadAll(&back)
	if err != nil || string(inflated) != content {
		t.Errorf("inflated %d bytes with %v, and they are not the content", len(inflated), err)
	}
}

func TestCompressionRefusesASizeBeyondTheLimit(t *testing.T) {
	_, _, err := deflating.unpack([]byte("\xff\xff\xff\xff\x07"))

	if !errors.Is(err, errs.Malformed) {
		t.Errorf("err = %v, want a Malformed Error", err)
	}
}
