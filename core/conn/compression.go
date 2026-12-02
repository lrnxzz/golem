package conn

import (
	"bytes"
	"compress/zlib"
	"io"

	"github.com/lrnxzz/golem/core/codec"
	"github.com/lrnxzz/golem/core/errs"
)

// maxInflated is the longest a content may get once inflated.
const maxInflated = 1 << 23

// compression is how content is packed once the server turns it on: behind
// its inflated size, and deflated from a threshold up. The zero value is off,
// and packs nothing.
type compression struct {
	on        bool
	threshold int
}

// pack writes content the way the other side expects it: as it is when
// compression is off, and otherwise behind its inflated size, which is zero
// when the content is too small to be worth deflating.
func (c compression) pack(out *codec.Writer, content []byte) {
	if !c.on {
		out.Raw(content)
		return
	}
	if len(content) < c.threshold {
		out.Count(0)
		out.Raw(content)
		return
	}

	out.Count(len(content))
	out.Raw(deflate(content))
}

// unpack undoes pack as far as the size. It returns what follows the size,
// and the size once inflated: zero when what follows went as it is.
func (c compression) unpack(packed []byte) ([]byte, int, error) {
	if !c.on {
		return packed, 0, nil
	}

	r := codec.Read(packed)
	size := r.Var[int32]()
	data := r.Rest()

	if err := r.Err(); err != nil {
		return nil, 0, err
	}
	if size < 0 || size > maxInflated {
		return nil, 0, errs.Malformed.Newf("content says it inflates to %d bytes", size)
	}

	return data, int(size), nil
}

func deflate(content []byte) []byte {
	var deflated bytes.Buffer

	stream := zlib.NewWriter(&deflated)
	stream.Write(content)
	stream.Close()

	return deflated.Bytes()
}

// An inflater undoes deflate for one content after another, with the same
// zlib reader. It inflates only what is read from it.
type inflater struct {
	source bytes.Reader
	stream io.ReadCloser

	// taken counts the bytes read since open.
	taken int

	// single is where ReadByte reads its one byte.
	single [1]byte
}

// open starts inflating data.
func (i *inflater) open(data []byte) error {
	i.source.Reset(data)
	i.taken = 0

	if i.stream != nil {
		return i.stream.(zlib.Resetter).Reset(&i.source, nil)
	}

	stream, err := zlib.NewReader(&i.source)
	if err != nil {
		return err
	}
	i.stream = stream

	return nil
}

func (i *inflater) Read(into []byte) (int, error) {
	n, err := i.stream.Read(into)
	i.taken += n

	return n, err
}

func (i *inflater) ReadByte() (byte, error) {
	_, err := io.ReadFull(i, i.single[:])

	return i.single[0], err
}
