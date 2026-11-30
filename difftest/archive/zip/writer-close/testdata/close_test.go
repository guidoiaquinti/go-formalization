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
)

var goleanCloseLastError = errors.New("last file close failure")
var goleanCloseOutputError = errors.New("archive close output failure")

type goleanCloseSink struct {
	bytes.Buffer
	limit int
}

func (s *goleanCloseSink) Write(p []byte) (int, error) {
	if s.limit >= 0 && len(p) > s.limit-s.Len() {
		n, _ := s.Buffer.Write(p[:s.limit-s.Len()])
		return n, goleanCloseOutputError
	}
	return s.Buffer.Write(p)
}

type goleanCloseCompressor struct{}

func (goleanCloseCompressor) Write(p []byte) (int, error) { return len(p), nil }
func (goleanCloseCompressor) Close() error                { return goleanCloseLastError }

func TestGoLeanWriterClose(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_ZIP_WRITER_CLOSE"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	dec := gob.NewDecoder(bufio.NewReader(file))
	for row := 0; ; row++ {
		var c struct {
			Closed, Last, Failure bool
			Offset                int64
			Limit                 int
			Comment               []byte
			Entries               []struct {
				Creator, Version, Flags, Method, Clock, Date uint16
				CRC, External                                uint32
				Compressed, Uncompressed, Offset             uint64
				Name, Extra, Comment                         []byte
			}
			Want string
		}
		if err := dec.Decode(&c); err == io.EOF {
			return
		} else if err != nil {
			t.Fatal(err)
		}
		sink := &goleanCloseSink{limit: c.Limit}
		w := Writer{cw: &countWriter{w: bufio.NewWriterSize(sink, 17), count: c.Offset}, closed: c.Closed, comment: string(c.Comment)}
		for _, e := range c.Entries {
			w.dir = append(w.dir, &header{
				FileHeader: &FileHeader{
					CreatorVersion: e.Creator, ReaderVersion: e.Version, Flags: e.Flags, Method: e.Method,
					ModifiedTime: e.Clock, ModifiedDate: e.Date, CRC32: e.CRC, ExternalAttrs: e.External,
					CompressedSize64: e.Compressed, UncompressedSize64: e.Uncompressed,
					Name: string(e.Name), Extra: e.Extra, Comment: string(e.Comment),
				}, offset: e.Offset,
			})
		}
		if c.Last {
			lastHeader := &header{FileHeader: &FileHeader{}, raw: !c.Failure}
			w.last = &fileWriter{header: lastHeader, comp: goleanCloseCompressor{}}
		}
		before := w.last
		err := w.Close()
		code := 0
		switch err {
		case nil:
		case goleanCloseLastError:
			code = 1
		case goleanCloseOutputError:
			code = 3
		default:
			if err.Error() != "zip: writer closed twice" {
				t.Fatalf("row %d: %v", row, err)
			}
			code = 2
		}
		if c.Last && (!before.closed || w.last != nil && w.last != before) {
			t.Fatalf("row %d: wrong final file close state", row)
		}
		fields := make([]string, sink.Len())
		for i, b := range sink.Bytes() {
			fields[i] = strconv.Itoa(int(b))
		}
		receipt := fmt.Sprintf("%d:%t:%t:%s", code, w.closed, c.Last && w.last == nil, strings.Join(fields, ","))
		if receipt != c.Want {
			t.Fatalf("row %d: Go %q, Lean %q", row, receipt, c.Want)
		}
	}
}
