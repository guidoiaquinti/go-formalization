package hex

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

type reviewStreamWriter struct {
	writes [][]byte
	err    error
}

func (w *reviewStreamWriter) Write(p []byte) (int, error) {
	w.writes = append(w.writes, bytes.Clone(p))
	if len(w.writes) == 1 {
		return 3, nil
	}
	return 3, w.err
}

type reviewStreamReader struct {
	pending string
	sizes   []int
}

func (r *reviewStreamReader) Read(p []byte) (int, error) {
	r.sizes = append(r.sizes, len(p))
	if len(r.sizes) == 1 {
		return copy(p, r.pending[:1]), nil
	}
	return copy(p, r.pending[1:]), io.EOF
}

func TestGoLeanHexStreamsReview(t *testing.T) {
	sentinel := errors.New("stop")
	writer := &reviewStreamWriter{err: sentinel}
	e, ok := NewEncoder(writer).(*encoder)
	if !ok || e == nil || e.w != writer || e.err != nil || e.out != ([bufferSize]byte{}) || len(writer.writes) != 0 {
		t.Fatal("NewEncoder must retain writer identity and start with zero internal state")
	}
	if nilWriter := NewEncoder(nil).(*encoder); nilWriter == e || nilWriter.w != nil {
		t.Fatal("NewEncoder must allocate a new encoder and retain a nil writer")
	}
	payload := bytes.Repeat([]byte{0xab}, 512)
	payload = append(payload, 0x10, 0x02, 0xf0)
	if n, err := e.Write(payload); n != 2 || err != sentinel || len(writer.writes) != 2 ||
		!bytes.Equal(writer.writes[0], bytes.Repeat([]byte("ab"), 512)) ||
		!bytes.Equal(writer.writes[1], []byte("1002f0")) {
		t.Fatalf("short writes must advance by the full chunk and round each returned byte count: %d, %v", n, err)
	}
	if n, err := e.Write([]byte{1}); n != 0 || err != sentinel || len(writer.writes) != 2 {
		t.Fatal("encoder.Write must retain a delegated error and suppress subsequent writes")
	}

	reader := &reviewStreamReader{pending: "aB?"}
	d, ok := NewDecoder(reader).(*decoder)
	if !ok || d == nil || d.r != reader || d.err != nil || d.in != nil || d.arr != ([bufferSize]byte{}) || len(reader.sizes) != 0 {
		t.Fatal("NewDecoder must retain reader identity and start with nil input and zero state")
	}
	if nilReader := NewDecoder(nil).(*decoder); nilReader == d || nilReader.r != nil {
		t.Fatal("NewDecoder must allocate a new decoder and retain a nil reader")
	}
	dst := []byte{0x55, 0x66}
	if n, err := d.Read(dst); n != 0 || err != nil || !bytes.Equal(dst, []byte{0x55, 0x66}) {
		t.Fatalf("the single leading digit should be buffered: %d, %v, %x", n, err, dst)
	}
	if n, err := d.Read(nil); n != 0 || err != nil ||
		len(reader.sizes) != 2 || reader.sizes[0] != 1024 || reader.sizes[1] != 1023 {
		t.Fatalf("empty destination must defer the odd-tail error while a pair remains: %d, %v", n, err)
	}
	if n, err := d.Read(dst); n != 1 || err != InvalidByteError('?') || !bytes.Equal(dst, []byte{0xab, 0x66}) {
		t.Fatalf("decoder.Read must decode the pair before exposing the invalid EOF tail: %d, %v, %x", n, err, dst)
	}
	if len(reader.sizes) != 2 {
		t.Fatal("decoder.Read must drain buffered bytes without reading again")
	}

	badPair := NewDecoder(&reviewStreamReader{pending: "x04"})
	if n, err := badPair.Read(dst); n != 0 || err != nil {
		t.Fatalf("single invalid byte without EOF should remain buffered: %d, %v", n, err)
	}
	if n, err := badPair.Read(dst); n != 0 || err != InvalidByteError('x') {
		t.Fatalf("first invalid pair must take precedence over a valid odd digit at EOF: %d, %v", n, err)
	}
}
