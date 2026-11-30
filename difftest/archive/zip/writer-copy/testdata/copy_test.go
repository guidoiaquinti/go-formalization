package zip

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
)

var (
	goleanCopyHeaderFailure  = errors.New("fixture header failure")
	goleanCopyPrepareFailure = errors.New("fixture prepare failure")
	goleanCopyReadFailure    = errors.New("fixture payload read failure")
	goleanCopyWriteFailure   = errors.New("fixture payload write failure")
)

type goleanCopyReader struct {
	data            []byte
	mode, bodyReads int
}

func (r *goleanCopyReader) ReadAt(p []byte, off int64) (int, error) {
	if off == 0 {
		if r.mode == 2 {
			return 0, goleanCopyHeaderFailure
		}
		return bytes.NewReader(r.data[:fileHeaderLen]).ReadAt(p, off)
	}
	r.bodyReads++
	n, err := bytes.NewReader(r.data).ReadAt(p, off)
	if r.mode == 5 {
		err = goleanCopyReadFailure
	}
	return n, err
}

type goleanCopyWriter struct {
	bytes.Buffer
	mode, header int
}

func (w *goleanCopyWriter) Write(p []byte) (int, error) {
	if w.mode == 6 && w.Len() == w.header && len(p) > 0 {
		return 0, goleanCopyWriteFailure
	}
	return w.Buffer.Write(p)
}

type goleanCopyPrior struct{}

func (goleanCopyPrior) Write(p []byte) (int, error) { return len(p), nil }
func (goleanCopyPrior) Close() error                { return goleanCopyPrepareFailure }

func TestGoLeanWriterCopy(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_ZIP_WRITER_COPY"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(bufio.NewReader(file))
	for row := 0; ; row++ {
		var c struct {
			Mode int
			Data []byte
			Want string
		}
		if err := decoder.Decode(&c); err == io.EOF {
			return
		} else if err != nil {
			t.Fatal(err)
		}
		name := "source"
		extra := []byte{7, 8, 9}
		switch c.Mode {
		case 4:
			name = strings.Repeat("x", 1<<16)
		case 7:
			name += "/"
		}
		sourcePayload := c.Data
		if c.Mode == 5 || c.Mode == 8 {
			sourcePayload = sourcePayload[:len(sourcePayload)/2]
		}
		headerBytes := make([]byte, fileHeaderLen)
		if c.Mode != 1 {
			binary.LittleEndian.PutUint32(headerBytes, fileHeaderSignature)
		}
		input := &goleanCopyReader{data: append(headerBytes, sourcePayload...), mode: c.Mode}
		f := File{
			FileHeader: FileHeader{Name: name, Extra: extra, Method: 99, CRC32: 123,
				CompressedSize64: uint64(len(c.Data)), UncompressedSize64: uint64(len(c.Data)) + 5,
				CompressedSize: 111, UncompressedSize: 222},
			zipr: input,
		}
		original := f.FileHeader
		headLen := fileHeaderLen + len(name) + len(extra)
		result := &goleanCopyWriter{mode: c.Mode, header: headLen}
		w := Writer{cw: &countWriter{w: result}}
		if c.Mode == 3 {
			w.last = &fileWriter{header: &header{}, comp: goleanCopyPrior{}}
		}
		err := w.Copy(&f)
		code := 0
		switch err {
		case nil:
		case ErrFormat:
			code = 1
		case goleanCopyHeaderFailure:
			code = 2
		case goleanCopyPrepareFailure:
			code = 3
		case errLongName:
			code = 4
		case goleanCopyReadFailure:
			code = 5
		case goleanCopyWriteFailure:
			code = 6
		default:
			if err.Error() != "zip: write to directory" {
				t.Fatalf("row %d: %v", row, err)
			}
			code = 7
		}
		if !reflect.DeepEqual(original, f.FileHeader) {
			t.Fatalf("row %d: source header mutated", row)
		}
		retained := len(w.dir) != 0
		if retained {
			stored := w.dir[0]
			c := original
			c.CompressedSize = uint32(c.CompressedSize64)
			c.UncompressedSize = uint32(c.UncompressedSize64)
			if len(w.dir) != 1 || stored.FileHeader == &f.FileHeader || !stored.raw ||
				!reflect.DeepEqual(c, *stored.FileHeader) || &stored.Extra[0] != &f.Extra[0] {
				t.Fatalf("row %d: destination did not retain a shallow raw header copy", row)
			}
		}
		if c.Mode == 0 || c.Mode == 5 || c.Mode == 8 {
			if result.Len() != headLen+len(sourcePayload) || !bytes.Equal(result.Bytes()[headLen:], sourcePayload) {
				t.Fatalf("row %d: wrong raw payload", row)
			}
		}
		if got := fmt.Sprintf("%d:%t:%t", code, retained, input.bodyReads != 0); got != c.Want {
			t.Fatalf("row %d mode %d: Go %q, Lean %q", row, c.Mode, got, c.Want)
		}
	}
}
