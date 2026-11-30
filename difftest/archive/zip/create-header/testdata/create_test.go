package zip

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

var (
	goleanCreatePreviousError   = errors.New("previous file failure")
	goleanCreateCompressorError = errors.New("compressor constructor failure")
	goleanCreateWriteError      = errors.New("local header sink failure")
)

type goleanCreateSink struct {
	failAt int
	writes [][]byte
}

func (w *goleanCreateSink) Write(p []byte) (int, error) {
	w.writes = append(w.writes, bytes.Clone(p))
	if len(w.writes) == w.failAt {
		return 0, goleanCreateWriteError
	}
	return len(p), nil
}

type goleanCreateCloser struct {
	io.Writer
	err error
}

func (c goleanCreateCloser) Close() error { return c.err }

func TestGoLeanCreateHeader(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_ZIP_CREATE_HEADER"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	dec := gob.NewDecoder(bufio.NewReader(file))
	octets := func(raw []byte) string {
		cells := make([]string, len(raw))
		for i, b := range raw {
			cells[i] = strconv.Itoa(int(b))
		}
		return strings.Join(cells, ",")
	}
	for row := 0; ; row++ {
		var c struct {
			Previous, Duplicate, Compressor, FailAt, NonUTF8, LongName, ExtraLength int
			Creator, Version, Flags, OldDate, OldTime                               uint16
			C32, U32                                                                uint32
			C64, U64                                                                uint64
			HasTime                                                                 bool
			Seconds                                                                 int64
			Offset                                                                  int
			Name, Comment, Want                                                     string
		}
		if err := dec.Decode(&c); err == io.EOF {
			return
		} else if err != nil {
			t.Fatal(err)
		}
		h := &FileHeader{
			Name: c.Name, Comment: c.Comment, NonUTF8: c.NonUTF8 != 0, Extra: bytes.Repeat([]byte{0x88}, c.ExtraLength),
			CreatorVersion: c.Creator, ReaderVersion: c.Version, Flags: c.Flags, Method: 99, CRC32: 0x1234,
			ModifiedDate: c.OldDate, ModifiedTime: c.OldTime,
			CompressedSize: c.C32, UncompressedSize: c.U32, CompressedSize64: c.C64, UncompressedSize64: c.U64,
		}
		if c.LongName != 0 {
			h.Name = strings.Repeat("x", 65536)
		}
		if c.HasTime {
			h.Modified = time.Unix(c.Seconds, 12345).In(time.FixedZone("fixture", c.Offset))
		}
		sink := &goleanCreateSink{failAt: c.FailAt}
		w := Writer{cw: &countWriter{w: sink, count: 111}}
		if c.Duplicate != 0 {
			w.dir = append(w.dir, &header{FileHeader: h})
		}
		dirBefore := len(w.dir)
		if c.Previous != 0 {
			w.last = &fileWriter{header: &header{FileHeader: &FileHeader{}, raw: c.Previous != 3}, closed: c.Previous == 1,
				comp: goleanCreateCloser{Writer: io.Discard, err: goleanCreatePreviousError}}
		}
		last := w.last
		calls := 0
		if c.Compressor != 0 {
			w.RegisterCompressor(99, func(out io.Writer) (io.WriteCloser, error) {
				calls++
				if c.Compressor == 2 {
					return nil, goleanCreateCompressorError
				}
				return goleanCreateCloser{Writer: out}, nil
			})
		}
		out, err := w.CreateHeader(h)
		code := 0
		switch err {
		case nil:
		case errLongName:
			code = 1
		case errLongExtra:
			code = 2
		case goleanCreateWriteError:
			code = 3
		case goleanCreatePreviousError:
			code = 4
		case ErrAlgorithm:
			code = 6
		case goleanCreateCompressorError:
			code = 7
		default:
			if err.Error() != "archive/zip: invalid duplicate FileHeader" {
				t.Fatalf("row %d: %v", row, err)
			}
			code = 5
		}
		writer := 0
		switch fw := out.(type) {
		case nil:
		case dirWriter:
			writer = 1
		case *fileWriter:
			writer = 2
			if w.last != fw || fw.FileHeader != h || fw.raw || fw.closed ||
				fw.compCount == nil || fw.compCount.count != 0 || fw.rawCount == nil ||
				fw.rawCount.count != 0 || fw.crc32.Sum32() != 0 {
				t.Fatalf("row %d: incorrect initialized file writer", row)
			}
		default:
			t.Fatalf("row %d: unexpected writer %T", row, out)
		}
		appended := len(w.dir) != dirBefore
		if appended && (len(w.dir) != dirBefore+1 || w.dir[dirBefore].FileHeader != h || w.dir[dirBefore].offset != 111 || w.dir[dirBefore].raw) {
			t.Fatalf("row %d: incorrect retained header", row)
		}
		if last != nil && !last.closed {
			t.Fatalf("row %d: prior writer left open", row)
		}
		lastState := 0
		if w.last != nil {
			if w.last == last {
				lastState = 1
			} else {
				lastState = 4
			}
		}
		for _, b := range h.Extra[:c.ExtraLength] {
			if b != 0x88 {
				t.Fatalf("row %d: input extra bytes mutated", row)
			}
		}
		var writes []string
		for i, raw := range sink.writes {
			opaque := ""
			switch i {
			case 0, 3:
				opaque = octets(raw)
			case 1:
				if string(raw) != h.Name {
					t.Fatalf("row %d: incorrect name write", row)
				}
			case 2:
				if !bytes.Equal(raw, h.Extra) {
					t.Fatalf("row %d: incorrect extra write", row)
				}
			}
			writes = append(writes, fmt.Sprintf("%d:%d:%s", i+1, len(raw), opaque))
		}
		got := fmt.Sprintf("%d:%t:%d:%d:%d|%d:%d:%d:%d:%d:%d:%d:%d:%d:%d:%d|%s|%s",
			code, appended, writer, lastState, calls, h.CreatorVersion, h.ReaderVersion, h.Flags, h.Method, h.ModifiedDate, h.ModifiedTime,
			len(h.Extra), h.CompressedSize, h.UncompressedSize, h.CompressedSize64, h.UncompressedSize64, octets(h.Extra[c.ExtraLength:]), strings.Join(writes, ";"))
		if got != c.Want {
			t.Fatalf("row %d: Go %q, Lean %q", row, got, c.Want)
		}
	}
}
