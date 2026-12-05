package gzip

import (
	"bytes"
	"compress/flate"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

var goLeanFlowFailure = errors.New("scripted gzip writer error")

type goLeanFlowSink struct {
	calls  [][]byte
	failAt int
}

func (s *goLeanFlowSink) Write(data []byte) (int, error) {
	i := len(s.calls)
	s.calls = append(s.calls, bytes.Clone(data))
	if i == s.failAt {
		return 0, goLeanFlowFailure
	}
	return len(data), nil
}

func TestGoLeanGzipWriterFlow(t *testing.T) {
	var rows strings.Builder
	actual, err := flate.NewWriter(io.Discard, flate.NoCompression)
	if err != nil {
		t.Fatal(err)
	}
	oracle, err := flate.NewWriter(io.Discard, flate.NoCompression)
	if err != nil {
		t.Fatal(err)
	}
	observe := func(header, closed, sticky bool, failAt, metadata int, data []byte) {
		fixed := []byte{31, 139, 8, 0, 42, 0, 0, 0, 0, 255}
		prefix := [][]byte{fixed}
		fields := Header{OS: 255, ModTime: time.Unix(42, 0)}
		if metadata != 0 {
			fixed[3] = 28
			fields.Extra, fields.Name, fields.Comment = []byte{1, 2}, "A", "é"
			prefix = append(prefix, []byte{2, 0}, []byte{1, 2}, []byte{'A'}, []byte{0}, []byte{233}, []byte{0})
		}
		if header {
			prefix = nil
		}
		offset := len(prefix)
		backend := func(operation int) (int, int, [][]byte) {
			sink := &goLeanFlowSink{failAt: failAt - offset}
			oracle.Reset(sink)
			var n int
			var err error
			switch operation {
			case 0:
				n, err = oracle.Write(data)
			case 1:
				err = oracle.Flush()
			case 2:
				err = oracle.Close()
			}
			code := 0
			if err != nil {
				if err != goLeanFlowFailure {
					t.Fatal(err)
				}
				code = 3
			}
			return n, code, sink.calls
		}
		count, writeError, writeCalls := backend(0)
		_, flushError, flushCalls := backend(1)
		_, closeError, closeCalls := backend(2)
		bit := func(b bool) int {
			if b {
				return 1
			}
			return 0
		}
		fmt.Fprintf(&rows, "%d %d %d %d %d %d %d %d %d %d", bit(header), bit(closed), 3*bit(sticky), failAt, count, writeError,
			flushError, closeError, bit(failAt == offset+len(closeCalls)), metadata)
		for _, b := range data {
			fmt.Fprintf(&rows, " %d", b)
		}
		rows.WriteByte('|')
		for i, backendCalls := range [][][]byte{writeCalls, flushCalls, closeCalls} {
			if i != 0 {
				rows.WriteString(" / ")
			}
			sink := &goLeanFlowSink{failAt: failAt}
			actual.Reset(sink)
			z := Writer{Header: fields, w: sink, level: NoCompression, compressor: actual, wroteHeader: header,
				closed: closed, size: 7, digest: 9, buf: [10]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}}
			if sticky {
				z.err = goLeanFlowFailure
			}
			var n int
			var err error
			switch i {
			case 0:
				n, err = z.Write(data)
			case 1:
				err = z.Flush()
			case 2:
				err = z.Close()
			}
			if err != z.err || (err != nil && err != goLeanFlowFailure) {
				t.Fatalf("operation %d: unexpected error %v", i, err)
			}
			var want [][]byte
			if !sticky && (!closed || i == 0) {
				if failAt >= 0 && failAt < len(prefix) {
					want = prefix[:failAt+1]
				} else {
					want = append(slices.Clone(prefix), backendCalls...)
					if i == 2 && closeError == 0 {
						want = append(want, []byte{9, 0, 0, 0, 7, 0, 0, 0})
					}
				}
			}
			if !slices.EqualFunc(sink.calls, want, bytes.Equal) {
				t.Fatalf("operation %d: writes %x, want %x", i, sink.calls, want)
			}
			code := 0
			if err != nil {
				code = 3
			}
			fmt.Fprintf(&rows, "%d %t %t %d %d %d ", n, z.wroteHeader, z.closed, code, z.digest, z.size)
			for j, b := range z.buf {
				if j != 0 {
					rows.WriteByte(',')
				}
				fmt.Fprint(&rows, b)
			}
		}
		rows.WriteByte('\n')
	}
	for _, data := range [][]byte{nil, []byte("x"), []byte("abc"), bytes.Repeat([]byte{0xff}, 32768), bytes.Repeat([]byte{1}, 65536)} {
		for _, failAt := range []int{-1, 0, 1, 3, 7, 8} {
			observe(false, false, false, failAt, 0, data)
			observe(false, false, false, failAt, 1, data)
			observe(true, true, false, failAt, 0, data)
			observe(true, false, true, failAt, 0, data)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for j := range 17000 {
			data := make([]byte, j%21)
			for i := range data {
				data[i] = byte(random.Uint32())
			}
			observe(j%3 != 0, j%8 == 0, j%3 == 2, j%11-1, j%2, data)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_GZIP_WRITER_FLOW_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
