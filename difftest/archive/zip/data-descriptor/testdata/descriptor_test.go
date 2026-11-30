package zip

import (
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

var descriptorErrors = []error{nil, io.EOF, io.ErrUnexpectedEOF, errors.New("descriptor fixture"), ErrChecksum}

type descriptorInput struct {
	data     []byte
	chunk    int
	terminal error
	read     int
}

func (r *descriptorInput) Read(dst []byte) (int, error) {
	n := copy(dst, r.data[:min(len(r.data), r.chunk)])
	r.data = r.data[n:]
	r.read += n
	if len(r.data) == 0 {
		return n, r.terminal
	}
	return n, nil
}

type descriptorOutput struct {
	calls []string
	count int
	err   error
}

func (w *descriptorOutput) Write(data []byte) (int, error) {
	parts := make([]string, len(data))
	for i, octet := range data {
		parts[i] = strconv.Itoa(int(octet))
	}
	w.calls = append(w.calls, strings.Join(parts, ","))
	return min(w.count, len(data)), w.err
}

func descriptorErrorCode(err error) int {
	for i, want := range descriptorErrors {
		if err == want {
			return i
		}
	}
	panic(fmt.Sprintf("unexpected error %v", err))
}

func TestGoLeanDataDescriptor(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_ZIP_DATA_DESCRIPTOR"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	for i := 0; ; i++ {
		var c struct {
			Mode, Error, Count                 int
			Enabled                            bool
			CRC, Compressed, Uncompressed      uint32
			LargeCompressed, LargeUncompressed uint64
			Data                               []byte
			Want                               string
		}
		if err := dec.Decode(&c); err == io.EOF && i > 0 {
			t.Logf("%d direct Go cases", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		var got string
		if c.Mode == 0 {
			r := &descriptorInput{data: c.Data, chunk: c.Count, terminal: descriptorErrors[c.Error]}
			err := readDataDescriptor(r, &File{FileHeader: FileHeader{CRC32: c.CRC}})
			got = fmt.Sprintf("%d|%d", r.read, descriptorErrorCode(err))
		} else {
			fh := &FileHeader{
				CRC32: c.CRC, CompressedSize: c.Compressed, UncompressedSize: c.Uncompressed,
				CompressedSize64: c.LargeCompressed, UncompressedSize64: c.LargeUncompressed,
			}
			if c.Enabled {
				fh.Flags = 8
			}
			w := &descriptorOutput{count: c.Count, err: descriptorErrors[c.Error]}
			entry := &fileWriter{header: &header{FileHeader: fh}, zipw: w}
			err := entry.writeDataDescriptor()
			packet := "skip"
			if len(w.calls) != 0 {
				packet = strings.Join(w.calls, ";")
			}
			got = fmt.Sprintf("%s|%d", packet, descriptorErrorCode(err))
		}
		if got != c.Want {
			t.Fatalf("row %d %+v: Go %q, Lean %q", i, c, got, c.Want)
		}
	}
}
