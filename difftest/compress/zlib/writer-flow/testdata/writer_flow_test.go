package zlib

import (
	"bytes"
	"compress/flate"
	"errors"
	"fmt"
	"hash/adler32"
	"io"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"
)

var goLeanFlowFailure = errors.New("scripted zlib writer failure")

type goLeanFlowSink struct {
	calls  [][]byte
	failAt int
}

func (sink *goLeanFlowSink) Write(data []byte) (int, error) {
	i := len(sink.calls)
	sink.calls = append(sink.calls, bytes.Clone(data))
	if i == sink.failAt {
		return 0, goLeanFlowFailure
	}
	return len(data), nil
}

func TestGoLeanZlibWriterFlow(t *testing.T) {
	var rows strings.Builder
	actual, err := flate.NewWriter(io.Discard, flate.NoCompression)
	if err != nil {
		t.Fatal(err)
	}
	oracle, err := flate.NewWriter(io.Discard, flate.NoCompression)
	if err != nil {
		t.Fatal(err)
	}
	sum := adler32.New()
	observe := func(header, sticky bool, failAt int, data []byte) {
		offset := 0
		if !header {
			offset = 1
		}
		headerError := !header && failAt == 0
		backend := func(operation int) (int, bool, [][]byte) {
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
			if err != nil && err != goLeanFlowFailure {
				t.Fatal(err)
			}
			return n, err != nil, sink.calls
		}
		writeCount, writeError, writeCalls := backend(0)
		_, flushError, flushCalls := backend(1)
		_, closeError, closeCalls := backend(2)
		trailerError := failAt == offset+len(closeCalls)
		bit := func(value bool) int {
			if value {
				return 1
			}
			return 0
		}
		fmt.Fprintf(&rows, "%d %d %d %d %d %d %d %d", bit(header), bit(sticky), bit(headerError), writeCount,
			bit(writeError), bit(flushError), bit(closeError), bit(trailerError))
		for _, b := range data {
			fmt.Fprintf(&rows, " %d", b)
		}
		rows.WriteByte('|')
		for i, calls := range [][][]byte{writeCalls, flushCalls, closeCalls} {
			if i != 0 {
				rows.WriteString(" / ")
			}
			sink := &goLeanFlowSink{failAt: failAt}
			actual.Reset(sink)
			sum.Reset()
			z := Writer{w: sink, level: NoCompression, compressor: actual, digest: sum,
				scratch: [4]byte{1, 2, 3, 4}, wroteHeader: header}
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
				t.Fatalf("operation %d: unexpected error %v and stored error %v", i, err, z.err)
			}
			var want [][]byte
			if !header {
				want = append(want, []byte{0x78, 0x01})
			}
			if !headerError && !sticky {
				want = append(want, calls...)
				if i == 2 && !closeError {
					want = append(want, []byte{0, 0, 0, 1})
				}
			}
			if !slices.EqualFunc(sink.calls, want, bytes.Equal) {
				t.Fatalf("operation %d header=%t sticky=%t failure=%d: writes %x, want %x", i, header, sticky, failAt, sink.calls, want)
			}
			fmt.Fprintf(&rows, "%d %t %t %d %d,%d,%d,%d", n, z.wroteHeader, z.err != nil, z.digest.Sum32(),
				z.scratch[0], z.scratch[1], z.scratch[2], z.scratch[3])
		}
		rows.WriteByte('\n')
	}
	for _, data := range [][]byte{nil, []byte("x"), []byte("abc"), bytes.Repeat([]byte{0xff}, 32768), bytes.Repeat([]byte{1}, 65536)} {
		for _, failAt := range []int{-1, 0, 1, 2} {
			observe(false, false, failAt, data)
			observe(true, false, failAt, data)
			observe(true, true, failAt, data)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for j := range 17000 {
			data := make([]byte, j%21)
			for i := range data {
				data[i] = byte(random.Uint32())
			}
			observe(j%3 != 0, j%3 == 2, j%5-1, data)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_ZLIB_WRITER_FLOW_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
