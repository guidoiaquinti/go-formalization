package tar

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"testing"
)

var (
	regularFileTransferSourceFailure = errors.New("regularFileTransfer source")
	regularFileTransferSinkFailure   = errors.New("regularFileTransfer sink")
)

type regularFileTransferSource struct {
	data  []byte
	pos   int
	mode  int
	calls int
}

func (s *regularFileTransferSource) Read(p []byte) (int, error) {
	s.calls++
	if s.calls > 1 {
		return 0, io.EOF
	}
	n := copy(p, s.data)
	s.pos += n
	if s.mode == 1 {
		return n, regularFileTransferSourceFailure
	}
	if s.mode == 2 {
		return n, nil
	}
	return n, io.EOF
}

type regularFileTransferSink struct {
	data     []byte
	capacity int
	fail     bool
	calls    int
}

func (s *regularFileTransferSink) Write(p []byte) (int, error) {
	s.calls++
	if s.fail {
		n := min(len(p), s.capacity)
		s.data = append(s.data, p[:n]...)
		return n, regularFileTransferSinkFailure
	}
	s.data = append(s.data, p...)
	return len(p), nil
}

type regularFileTransferFastSource struct {
	*regularFileTransferSource
	fastCalls int
}

func (s *regularFileTransferFastSource) WriteTo(w io.Writer) (int64, error) {
	s.fastCalls++
	return io.Copy(w, s.regularFileTransferSource)
}

type regularFileTransferFastSink struct {
	*regularFileTransferSink
	fastCalls int
}

func (s *regularFileTransferFastSink) ReadFrom(r io.Reader) (int64, error) {
	s.fastCalls++
	return io.Copy(s.regularFileTransferSink, r)
}

func regularFileTransferReply(err error) string {
	switch err {
	case nil:
		return "ok"
	case regularFileTransferSourceFailure:
		return "source"
	case regularFileTransferSinkFailure:
		return "sink"
	case ErrWriteTooLong:
		return "too-long"
	case io.EOF:
		return "eof"
	case io.ErrUnexpectedEOF:
		return "unexpected-eof"
	default:
		return "other:" + err.Error()
	}
}

func TestGoLeanTarRegularFile(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_TAR_REGULAR_FILE"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	add := func(remaining, available, capacity, requested, srcMode, dstErr, fast int, observed int64) {
		t.Helper()
		payload := make([]byte, max(available, requested))
		for i := range payload {
			payload[i] = byte(i*7 + 11)
		}
		newSink := func() *regularFileTransferSink {
			return &regularFileTransferSink{capacity: capacity, fail: dstErr == 1}
		}

		readSource := &regularFileTransferSource{data: payload[:available], mode: srcMode}
		reader := &regFileReader{r: readSource, nb: int64(remaining)}
		buf := bytes.Repeat([]byte{0xff}, requested)
		nr, er := reader.Read(buf)
		if !bytes.Equal(buf[:nr], payload[:nr]) || !bytes.Equal(buf[nr:], bytes.Repeat([]byte{0xff}, requested-nr)) ||
			readSource.calls > 1 || readSource.pos != nr {
			t.Fatal("regFileReader.Read incorrect payload or source calls")
		}
		writeSink := newSink()
		writer := &regFileWriter{w: writeSink, nb: int64(remaining)}
		nw, ew := writer.Write(payload[:requested])
		if !bytes.Equal(writeSink.data, payload[:nw]) || writeSink.calls > 1 {
			t.Fatal("regFileWriter.Write incorrect sink payload or calls")
		}

		sourceMode := srcMode % 2
		toSource, toSink := &regularFileTransferSource{data: payload[:available], mode: sourceMode}, newSink()
		toReader := &regFileReader{r: toSource, nb: int64(remaining)}
		fastSink := &regularFileTransferFastSink{regularFileTransferSink: toSink}
		var toWriter io.Writer = toSink
		if fast == 1 {
			toWriter = fastSink
		}
		nt, et := toReader.WriteTo(toWriter)
		if !bytes.Equal(toSink.data, payload[:nt]) {
			t.Fatal("regFileReader.WriteTo incorrect sink payload")
		}

		fromSource, fromSink := &regularFileTransferSource{data: payload[:available], mode: sourceMode}, newSink()
		fromWriter := &regFileWriter{w: fromSink, nb: int64(remaining)}
		fastSource := &regularFileTransferFastSource{regularFileTransferSource: fromSource}
		var fromReader io.Reader = fromSource
		if fast == 1 {
			fromReader = fastSource
		}
		nf, ef := fromWriter.ReadFrom(fromReader)
		if !bytes.Equal(fromSink.data, payload[:nf]) {
			t.Fatal("regFileWriter.ReadFrom incorrect sink payload")
		}

		ro, wo := regFileReader{nb: observed}, regFileWriter{nb: observed}
		for _, reader := range []*regFileReader{reader, toReader} {
			if reader.logicalRemaining() != reader.nb || reader.physicalRemaining() != reader.nb {
				t.Fatal("reader accessors did not observe the transitioned state")
			}
		}
		for _, writer := range []*regFileWriter{writer, fromWriter} {
			if writer.logicalRemaining() != writer.nb || writer.physicalRemaining() != writer.nb {
				t.Fatal("writer accessors did not observe the transitioned state")
			}
		}
		fmt.Fprintf(out, "%d %d %d %d %d %d %d %d\t", remaining, available, capacity, requested, srcMode, dstErr, fast, observed)
		fmt.Fprintf(out, "%d:%d:%s:%t | %d:%d:%s:%t | %d:%d:%d:%s:%d | %d:%d:%d:%s:%d | %d:%d:%d:%d\n",
			nr, reader.nb, regularFileTransferReply(er), readSource.calls == 1, nw, writer.nb, regularFileTransferReply(ew), writeSink.calls == 1,
			nt, toSource.pos, toReader.nb, regularFileTransferReply(et), fastSink.fastCalls,
			nf, fromSource.pos, fromWriter.nb, regularFileTransferReply(ef), fastSource.fastCalls,
			ro.logicalRemaining(), ro.physicalRemaining(), wo.logicalRemaining(), wo.physicalRemaining())
	}
	sizes := []int{0, 1, 5, 17}
	bounds := []int64{math.MinInt64, -1, 0, 1, math.MaxInt64}
	for _, remaining := range sizes {
		for _, available := range sizes {
			for _, request := range sizes {
				for srcMode := range 3 {
					for combination := range 4 {
						add(remaining, available, request/2, request, srcMode, combination&1, combination>>1,
							bounds[(remaining+available+request+combination)%len(bounds)])
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 512))
		for range 16800 {
			add(random.IntN(128), random.IntN(128), random.IntN(128), random.IntN(128),
				random.IntN(3), random.IntN(2), random.IntN(2), int64(random.Uint64()))
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}
