package zlib

import (
	"bytes"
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

var (
	goLeanInflaterFailure = errors.New("scripted inflatable read error")
	goLeanTrailerFailure  = errors.New("scripted trailer error")
	goLeanCloseFailure    = errors.New("scripted close error")
)

type goLeanInflater struct {
	data                    []byte
	readError, errorOnClose error
	reads, closes           int
}

func (f *goLeanInflater) Read(p []byte) (int, error) {
	f.reads++
	return copy(p, f.data), f.readError
}

func (f *goLeanInflater) Close() error {
	f.closes++
	return f.errorOnClose
}

type goLeanFlowSource struct {
	*bytes.Reader
	terminal error
}

func (source goLeanFlowSource) Read(p []byte) (int, error) {
	n, err := source.Reader.Read(p)
	if err == io.EOF {
		err = source.terminal
	}
	return n, err
}

func TestGoLeanZlibReaderFlow(t *testing.T) {
	var rows strings.Builder
	errs := []error{nil, io.EOF, io.ErrUnexpectedEOF, ErrChecksum, goLeanInflaterFailure, goLeanTrailerFailure, goLeanCloseFailure}
	code := func(err error) int {
		for i, candidate := range errs {
			if err == candidate {
				return i
			}
		}
		t.Fatalf("unexpected error %v", err)
		return -1
	}
	observe := func(sticky, inflateError, terminal, closeError int, data, trailer []byte) {
		backend := &goLeanInflater{data: data, readError: errs[inflateError], errorOnClose: errs[closeError]}
		source := goLeanFlowSource{bytes.NewReader(trailer), errs[terminal]}
		z := reader{r: source, decompressor: backend, digest: adler32.New(), err: errs[sticky], scratch: [4]byte{1, 2, 3, 4}}
		dst := bytes.Repeat([]byte{165}, len(data)+2)
		n, err := z.Read(dst)
		if err != z.err {
			t.Fatalf("returned error %v differs from stored %v", err, z.err)
		}
		fmt.Fprintf(&rows, "%d %d %d %d %d", sticky, inflateError, terminal, closeError, len(data))
		for _, chunk := range [][]byte{data, trailer} {
			for _, b := range chunk {
				fmt.Fprintf(&rows, " %d", b)
			}
		}
		fmt.Fprintf(&rows, "|%d %d %d %d %d %d,%d,%d,%d", n, code(err), backend.reads, len(trailer)-source.Len(),
			z.digest.Sum32(), z.scratch[0], z.scratch[1], z.scratch[2], z.scratch[3])
		for _, b := range dst {
			fmt.Fprintf(&rows, " %d", b)
		}
		closeErr := z.Close()
		if closeErr != z.err {
			t.Fatalf("Close returned %v with stored error %v", closeErr, z.err)
		}
		fmt.Fprintf(&rows, " / %d %t\n", code(closeErr), backend.closes == 1)
	}
	for i := range 6 {
		data := bytes.Repeat([]byte{255}, i)
		match := binary.BigEndian.AppendUint32(nil, adler32.Checksum(data))
		for _, initial := range []int{0, 1, 4} {
			for _, received := range []int{0, 1, 4} {
				observe(initial, received, 1, 0, data, match[:min(i, 4)])
			}
			observe(initial, 1, 5, 6, data, match[:i%5])
			observe(initial, 1, 1, 6, data, match)
			observe(initial, 1, 1, 0, data, []byte{0, 0, 0, 0})
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for j := range 17000 {
			data := make([]byte, j%35)
			for i := range data {
				data[i] = byte(random.Uint32())
			}
			trailer := binary.BigEndian.AppendUint32(nil, adler32.Checksum(data))
			trailer = append(trailer, 0x55)
			if j%3 == 0 {
				trailer[3] ^= 1
			}
			observe([]int{0, 0, 0, 1, 4}[j%5], []int{0, 1, 1, 4}[j%4], 1+4*(j%2), 6*(j%2), data, trailer[:j%6])
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_ZLIB_READER_FLOW_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
