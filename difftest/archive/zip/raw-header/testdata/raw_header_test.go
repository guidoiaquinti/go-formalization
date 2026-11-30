package zip

import (
	"bytes"
	"encoding/gob"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

type localHeaderFixture struct {
	Mode, NameLength, ExtraLength, Previous, FailAt, Initial, Limit int
	Version, Flags, Method, ModifiedTime, ModifiedDate              uint16
	CRC                                                             uint32
	Compressed, Uncompressed                                        uint64
	Raw, Duplicate, Directory                                       bool
	Want                                                            string
}

var errLocalWrite = errors.New("local header write fixture")
var errPreviousClose = errors.New("previous close fixture")

type rawHeaderSink struct {
	t           *testing.T
	name        string
	extra       []byte
	fail, limit int
	direct      bool
	calls       []string
}

func (w *rawHeaderSink) WriteString(s string) (int, error) {
	return w.record([]byte(s), true)
}

func (w *rawHeaderSink) Write(p []byte) (int, error) { return w.record(p, false) }

func (w *rawHeaderSink) record(p []byte, text bool) (int, error) {
	i := len(w.calls) + 1
	var content string
	switch i {
	case 1, 4:
		fields := make([]string, len(p))
		for j, value := range p {
			fields[j] = strconv.Itoa(int(value))
		}
		content = strings.Join(fields, ",")
	case 2:
		if string(p) != w.name || text != w.direct {
			w.t.Fatal("name bytes or Writer dispatch differ")
		}
	case 3:
		if !bytes.Equal(p, w.extra) {
			w.t.Fatal("extra bytes differ")
		}
	default:
		w.t.Fatal("unexpected extra write")
	}
	w.calls = append(w.calls, fmt.Sprintf("%d:%d:%s", i, len(p), content))
	var err error
	if i == w.fail {
		err = errLocalWrite
	}
	return min(len(p), w.limit), err
}

type headerTestCloser struct {
	count *int
	err   error
}

func (c headerTestCloser) Write(p []byte) (int, error) { return len(p), nil }
func (c headerTestCloser) Close() error {
	*c.count++
	return c.err
}

func observeRawHeader(t *testing.T, c localHeaderFixture) string {
	t.Helper()
	name := strings.Repeat("\xff", c.NameLength)
	if c.Directory && len(name) > 0 {
		name = name[:len(name)-1] + "/"
	}
	fh := &FileHeader{
		Name: name, Extra: bytes.Repeat([]byte{0xa6}, c.ExtraLength),
		ReaderVersion: c.Version, Flags: c.Flags, Method: c.Method,
		ModifiedTime: c.ModifiedTime, ModifiedDate: c.ModifiedDate, CRC32: c.CRC,
		CompressedSize64: c.Compressed, UncompressedSize64: c.Uncompressed,
		CompressedSize: 17, UncompressedSize: 29,
	}
	sink := &rawHeaderSink{t: t, name: name, extra: fh.Extra, fail: c.FailAt, limit: c.Limit, direct: c.Mode == 0}
	if c.Mode == 0 {
		err := writeHeader(sink, &header{FileHeader: fh, raw: c.Raw})
		return fmt.Sprintf("%d|%s", localHeaderStatus(t, err), strings.Join(sink.calls, ";"))
	}

	w := &Writer{cw: &countWriter{w: sink, count: int64(c.Initial)}}
	var calls int
	if c.Previous != 0 {
		var err error
		if c.Previous == 3 {
			err = errPreviousClose
		}
		w.last = &fileWriter{
			header: &header{FileHeader: &FileHeader{}}, closed: c.Previous == 1,
			comp: headerTestCloser{&calls, err}, crc32: crc32.NewIEEE(),
			compCount: &countWriter{}, rawCount: &countWriter{},
		}
	}
	prior := w.last
	// Earlier pointer equality does not constitute a duplicate. Only the last entry does.
	w.dir = append(w.dir, &header{FileHeader: fh})
	lastHeader := &FileHeader{Name: name}
	if c.Duplicate {
		lastHeader = fh
	}
	w.dir = append(w.dir, &header{FileHeader: lastHeader})
	if c.Mode == 1 {
		err := w.prepare(fh)
		return fmt.Sprintf("%d:%d:%d", localHeaderStatus(t, err), priorState(prior), calls)
	}
	out, err := w.CreateRaw(fh)
	status := localHeaderStatus(t, err)
	prep := 0
	if status >= 4 {
		prep = status
	}
	entry := "-"
	if len(w.dir) == 3 {
		h := w.dir[2]
		if h.FileHeader != fh || !h.raw {
			t.Fatal("appended header failed to retain pointer and raw flag")
		}
		entry = strconv.FormatUint(h.offset, 10)
	} else if len(w.dir) != 2 {
		t.Fatal("unexpected directory length")
	}
	writer := 0
	switch f := out.(type) {
	case nil:
		if w.last != prior {
			t.Fatal("failed create changed the last writer pointer")
		}
	case dirWriter:
		writer = 1
		if w.last != nil {
			t.Fatal("directory create did not clear last writer")
		}
	case *fileWriter:
		writer = 2
		if w.last != f || f.header != w.dir[2] || f.zipw != w.cw {
			t.Fatal("file writer was not attached to the new entry and writer")
		}
	default:
		t.Fatalf("unexpected writer %T", out)
	}
	return fmt.Sprintf("%d:%d:%d|%d|%d:%d|%s|%d|%d|%s", prep, priorState(prior), calls,
		status, fh.CompressedSize, fh.UncompressedSize, entry, writer, w.cw.count, strings.Join(sink.calls, ";"))
}

func priorState(prior *fileWriter) int {
	if prior == nil {
		return 0
	}
	if prior.closed {
		return 1
	}
	return 2
}

func localHeaderStatus(t *testing.T, err error) int {
	t.Helper()
	switch err {
	case nil:
		return 0
	case errLongName:
		return 1
	case errLongExtra:
		return 2
	case errLocalWrite:
		return 3
	case errPreviousClose:
		return 4
	default:
		if err.Error() == "archive/zip: invalid duplicate FileHeader" {
			return 5
		}
		t.Fatalf("unexpected error identity or message %v", err)
		return -1
	}
}

func TestGoLeanRawHeader(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_ZIP_RAW_HEADER"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	for i := 0; ; i++ {
		var c localHeaderFixture
		if err := dec.Decode(&c); err == io.EOF && i > 0 {
			t.Logf("%d direct Go cases", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		if got := observeRawHeader(t, c); got != c.Want {
			t.Fatalf("row %d %+v: Go %q, Lean %q", i, c, got, c.Want)
		}
	}
}
