package gzip

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

var goLeanInflaterError = errors.New("scripted inflater read error")
var goLeanCloseError = errors.New("scripted inflater close error")

type goLeanInflater struct {
	output                []byte
	readError, closeError error
	reads, resets, closes int
}

func (f *goLeanInflater) Read(p []byte) (int, error) {
	f.reads++
	if f.reads != 1 {
		return 0, io.EOF
	}
	return copy(p, f.output), f.readError
}
func (f *goLeanInflater) Close() error {
	f.closes++
	return f.closeError
}
func (f *goLeanInflater) Reset(io.Reader, []byte) error {
	f.resets++
	return nil
}

func TestGoLeanGzipReaderFlow(t *testing.T) {
	var rows strings.Builder
	errs := []error{nil, io.EOF, io.ErrUnexpectedEOF, ErrHeader, goLeanInflaterError, ErrChecksum, goLeanCloseError}
	code := func(err error) int {
		for i, candidate := range errs {
			if err == candidate {
				return i
			}
		}
		t.Fatalf("unexpected error %v", err)
		return -1
	}
	observe := func(multi bool, sticky, inflate, closeError int, size uint32, output, compressed []byte) {
		flag := 0
		if multi {
			flag = 1
		}
		source := bytes.NewReader(compressed)
		inflater := &goLeanInflater{output: output, readError: errs[inflate], closeError: errs[closeError]}
		z := Reader{r: source, decompressor: inflater, size: size, err: errs[sticky], multistream: multi}
		dst := bytes.Repeat([]byte{165}, len(output)+2)
		n, err := z.Read(dst)
		fmt.Fprintf(&rows, "%d %d %d %d %d %d", flag, sticky, inflate, closeError, size, len(output))
		for _, data := range [][]byte{output, compressed} {
			for _, b := range data {
				fmt.Fprintf(&rows, " %d", b)
			}
		}
		fmt.Fprintf(&rows, "|%d %d %d %d %d %d %d %d", n, code(err), code(z.err), inflater.reads, inflater.resets,
			len(compressed)-source.Len(), z.digest, z.size)
		for _, b := range dst {
			fmt.Fprintf(&rows, " %d", b)
		}
		stored, calls := z.err, inflater.closes
		closeErr := z.Close()
		if z.err != stored || inflater.closes != calls+1 || closeErr != errs[closeError] {
			t.Fatalf("Close altered reader error or did not delegate: stored=%v close=%v", z.err, closeErr)
		}
		fmt.Fprintf(&rows, " / %d\n", code(closeErr))
	}
	const header = "\x1f\x8b\x08\x00\x00\x00\x00\x00\x00\xff"
	for _, data := range [][]byte{nil, []byte("x"), []byte("abcdef")} {
		valid := binary.LittleEndian.AppendUint32(nil, crc32.ChecksumIEEE(data))
		valid = binary.LittleEndian.AppendUint32(valid, uint32(len(data)))
		next := append(bytes.Clone(valid), header...)
		next = append(next, make([]byte, 8)...)
		wrongSize := bytes.Clone(valid)
		wrongSize[4] ^= 1
		for _, source := range [][]byte{nil, valid[:7], valid, next, wrongSize, append(bytes.Clone(valid), 1)} {
			for _, multi := range []bool{false, true} {
				for _, err := range []int{0, 1, 4} {
					observe(multi, 0, err, 6, 0, data, source)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for j := range 17000 {
			data := make([]byte, j%31)
			for i := range data {
				data[i] = byte(random.Uint32())
			}
			size := random.Uint32()
			if j%2 == 0 {
				size = 0
			}
			trailer := binary.LittleEndian.AppendUint32(nil, crc32.ChecksumIEEE(data))
			trailer = binary.LittleEndian.AppendUint32(trailer, size+uint32(len(data)))
			if j%3 == 0 {
				trailer[0] ^= 1
			}
			if j%5 == 0 {
				trailer = trailer[:j%8]
			}
			if j%7 == 0 {
				trailer = append(trailer, header...)
				trailer = append(trailer, make([]byte, 8)...)
			}
			observe(j%2 == 0, []int{0, 0, 0, 1, 4}[j%5], []int{1, 1, 1, 0, 4}[j%5], 6*(j%2), size, data, trailer)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_GZIP_READER_FLOW_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
