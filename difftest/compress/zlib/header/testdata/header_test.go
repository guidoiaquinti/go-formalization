package zlib

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/adler32"
	"io"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

var goLeanHeaderError = errors.New("scripted header failure")

type goLeanHeaderSink struct {
	calls  [][]byte
	failAt int
}

func (sink *goLeanHeaderSink) Write(data []byte) (int, error) {
	index := len(sink.calls)
	sink.calls = append(sink.calls, bytes.Clone(data))
	if index == sink.failAt {
		return 0, goLeanHeaderError
	}
	return len(data), nil
}

func TestGoLeanZlibHeader(t *testing.T) {
	var rows strings.Builder
	shared, err := flate.NewWriter(io.Discard, DefaultCompression)
	if err != nil {
		t.Fatal(err)
	}
	digest := adler32.New()
	observe := func(level, prior, failAt int, dict []byte) {
		sink := &goLeanHeaderSink{failAt: failAt}
		z, err := NewWriterLevelDict(sink, level, dict)
		if err != nil {
			t.Fatal(err)
		}
		z.scratch = [4]byte{1, 2, 3, 4}
		if prior != 0 {
			z.compressor, z.digest = shared, digest
		}
		err = z.writeHeader()
		failed := failAt == 0 || (failAt == 1 && dict != nil)
		if (err != nil) != failed || (err != nil && err != goLeanHeaderError) || !z.wroteHeader ||
			(prior != 0 && (z.compressor != shared || z.digest != digest)) ||
			(prior == 0 && ((z.compressor == nil) != failed || (z.digest == nil) != failed)) {
			t.Fatalf("level %d dictionary length %d failAt %d: unexpected state or error %v", level, len(dict), failAt, err)
		}
		wantCalls := 1
		if dict != nil && failAt != 0 {
			wantCalls = 2
		}
		if len(sink.calls) != wantCalls {
			t.Fatalf("got %d calls want %d", len(sink.calls), wantCalls)
		}
		header := sink.calls[0]
		if len(header) != 2 || header[0] != 120 || (header[1]&32 != 0) != (dict != nil) ||
			binary.BigEndian.Uint16(header)%31 != 0 {
			t.Fatalf("invalid header %x", header)
		}
		if wantCalls == 2 {
			var low, high uint32 = 1, 0
			for _, b := range dict {
				low = (low + uint32(b)) % 65521
				high = (high + low) % 65521
			}
			if got := binary.BigEndian.Uint32(sink.calls[1]); got != high<<16|low {
				t.Fatalf("dictionary Adler-32 %#x want %#x", got, high<<16|low)
			}
		}
		flag := 0
		if dict != nil {
			flag = 1
		}
		fmt.Fprintf(&rows, "%d %d %d %d", level, flag, prior, failAt)
		for _, b := range dict {
			fmt.Fprintf(&rows, " %d", b)
		}
		fmt.Fprintf(&rows, "|%t %t %t %t 4", failed, z.compressor != nil, z.digest != nil, z.wroteHeader)
		for _, b := range z.scratch {
			fmt.Fprintf(&rows, " %d", b)
		}
		for _, call := range sink.calls {
			fmt.Fprintf(&rows, " / %d", len(call))
			for _, b := range call {
				fmt.Fprintf(&rows, " %d", b)
			}
		}
		rows.WriteByte('\n')
	}
	for level := HuffmanOnly; level <= BestCompression; level++ {
		for _, dict := range [][]byte{nil, {}, {0xff, 0, 1}} {
			for _, failure := range []int{-1, 0, 1, 2} {
				prior := 1
				if failure != 2 {
					prior = 0
				}
				observe(level, prior, failure, dict)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for j := range 17000 {
			var dict []byte
			if j%3 != 0 {
				dict = make([]byte, j%29)
				for i := range dict {
					dict[i] = byte(random.Uint32())
				}
			}
			observe(random.IntN(12)-2, 1, j%4-1, dict)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_ZLIB_HEADER_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
