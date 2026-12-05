package tar

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"testing"
)

var (
	transferPrior         = errors.New("prior transfer")
	transferSourceFailure = errors.New("transfer source")
	transferSinkFailure   = errors.New("transfer sink")
)

type transferSource struct {
	data  []byte
	pos   int
	fail  bool
	calls int
}

func (s *transferSource) Read(p []byte) (int, error) {
	s.calls++
	if s.calls > 1 {
		return 0, io.EOF
	}
	n := copy(p, s.data)
	s.pos += n
	if s.fail {
		return n, transferSourceFailure
	}
	return n, io.EOF
}

type transferSink struct {
	data     []byte
	capacity int
	fail     bool
	calls    int
}

func (s *transferSink) Write(p []byte) (int, error) {
	s.calls++
	if s.fail {
		n := min(len(p), s.capacity)
		s.data = append(s.data, p[:n]...)
		return n, transferSinkFailure
	}
	s.data = append(s.data, p...)
	return len(p), nil
}

type transferFastSource struct {
	*transferSource
	fastCalls int
}

func (s *transferFastSource) WriteTo(w io.Writer) (int64, error) {
	s.fastCalls++
	return io.Copy(w, s.transferSource)
}

type transferFastSink struct {
	*transferSink
	fastCalls int
}

func (s *transferFastSink) ReadFrom(r io.Reader) (int64, error) {
	s.fastCalls++
	return io.Copy(s.transferSink, r)
}

func transferReply(err error) string {
	switch err {
	case nil:
		return "ok"
	case transferSourceFailure:
		return "source"
	case transferSinkFailure:
		return "sink"
	case transferPrior:
		return "prior"
	case ErrWriteTooLong:
		return "too-long"
	case io.ErrUnexpectedEOF:
		return "unexpected-eof"
	default:
		return "other:" + err.Error()
	}
}

func TestGoLeanTarRegularTransfer(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_TAR_REGULAR_TRANSFER"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	add := func(remaining, available, capacity, srcErr, dstErr, fast, sticky int) {
		t.Helper()
		data := make([]byte, available)
		for index := range data {
			data[index] = byte(index*7 + 11)
		}
		var prior error
		if sticky == 1 {
			prior = transferPrior
		}
		newPair := func() (*transferSource, *transferSink) {
			return &transferSource{data: data, fail: srcErr == 1},
				&transferSink{capacity: capacity, fail: dstErr == 1}
		}

		source, sink := newPair()
		rf := &regFileReader{r: source, nb: int64(remaining)}
		reader := &Reader{r: source, curr: rf, pad: 17, err: prior}
		fastSink := &transferFastSink{transferSink: sink}
		var dst io.Writer = sink
		if fast == 1 {
			dst = fastSink
		}
		readCount, readErr := reader.writeTo(dst)
		if reader.curr != rf || reader.pad != 17 || readCount != int64(len(sink.data)) ||
			!bytes.Equal(sink.data, data[:readCount]) || (sticky == 1 && (source.calls != 0 || sink.calls != 0)) {
			t.Fatal("reader changed unrelated state or transferred an unexpected prefix")
		}

		writerSource, writerSink := newPair()
		wf := &regFileWriter{w: writerSink, nb: int64(remaining)}
		writer := &Writer{w: writerSink, curr: wf, pad: 23, err: prior}
		fastSource := &transferFastSource{transferSource: writerSource}
		var src io.Reader = writerSource
		if fast == 1 {
			src = fastSource
		}
		writeCount, writeErr := writer.readFrom(src)
		if writer.curr != wf || writer.pad != 23 || writeCount != int64(len(writerSink.data)) ||
			!bytes.Equal(writerSink.data, data[:writeCount]) || (sticky == 1 && (writerSource.calls != 0 || writerSink.calls != 0)) {
			t.Fatal("writer changed unrelated state or transferred an unexpected prefix")
		}

		fmt.Fprintf(out, "%d %d %d %d %d %d %d\t", remaining, available, capacity, srcErr, dstErr, fast, sticky)
		fmt.Fprintf(out, "%d:%d:%d:%s:%s:%d | %d:%d:%d:%s:%s:%d\n",
			readCount, source.pos, rf.nb, transferReply(readErr), transferReply(reader.err), fastSink.fastCalls,
			writeCount, writerSource.pos, wf.nb, transferReply(writeErr), transferReply(writer.err), fastSource.fastCalls)
	}
	for _, remaining := range []int{0, 1, 5, 17} {
		for _, available := range []int{0, 1, 5, 17} {
			for _, cap := range []int{0, 1, 5, 17} {
				for mode := range 16 {
					add(remaining, available, cap, mode&1, mode>>1&1, mode>>2&1, mode>>3&1)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 512))
		for range 16800 {
			flags := random.IntN(16)
			add(random.IntN(128), random.IntN(128), random.IntN(128), flags&1, flags>>1&1, flags>>2&1, flags>>3&1)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}
