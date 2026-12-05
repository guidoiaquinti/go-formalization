package bufio

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

var errFixtureSource = errors.New("fixture source error")

type fixtureFeed struct {
	bytes                 []byte
	chunk, idle, terminal int
	requests              []byte
}

func (s *fixtureFeed) Read(p []byte) (int, error) {
	s.requests = append(s.requests, byte(len(p)))
	if s.idle > 0 {
		s.idle--
		return 0, nil
	}
	n := copy(p[:min(s.chunk, len(p))], s.bytes)
	s.bytes = s.bytes[n:]
	if len(s.bytes) == 0 {
		switch {
		case s.terminal == 1 || s.terminal == 0 && n == 0:
			return n, io.EOF
		case s.terminal == 2:
			return n, errFixtureSource
		case s.terminal == 4 && n == 0:
			return -1, nil
		}
	}
	return n, nil
}

func readerBytes(data []byte) string {
	list := make([]string, len(data))
	for i, value := range data {
		list[i] = strconv.Itoa(int(value))
	}
	return "[" + strings.Join(list, ",") + "]"
}

func readerPanic(run func()) (id int) {
	defer func() {
		switch p := recover(); p {
		case nil:
		case "bufio: tried to fill full buffer":
			id = 1
		case errNegativeRead:
			id = 2
		case "bufio: tried to rewind past start of buffer":
			id = 3
		default:
			panic(p)
		}
	}()
	run()
	return
}

func TestGoLeanReaderLines(t *testing.T) {
	dir := os.Getenv("GOLEAN_BUFIO_READER_LINES_DIR")
	data, err := os.ReadFile(filepath.Join(dir, "input"))
	if err != nil {
		t.Fatal(err)
	}
	errs := []error{nil, io.EOF, errFixtureSource, io.ErrNoProgress, ErrNegativeCount, ErrBufferFull, ErrInvalidUnreadByte, ErrInvalidUnreadRune}
	errorID := func(err error) int {
		for i, e := range errs {
			if err == e {
				return i
			}
		}
		t.Fatalf("unexpected error %v", err)
		return -1
	}
	var output strings.Builder
	for i, row := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		var size, start, end, sticky, lastByte, lastRune, delimiter, length, chunk, idle, terminal, bufferStart, sourceStart, profile int
		_, err := fmt.Sscan(row, &size, &start, &end, &sticky, &lastByte, &lastRune, &delimiter, &length, &chunk, &idle, &terminal, &bufferStart, &sourceStart, &profile)
		if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		makeBytes := func(n, offset int) []byte {
			pattern := []byte{65, 13, 10, 255, 66, 66, 10, 67, 13, 68, 0, 69, 13, 10, 70, 71}
			data := make([]byte, n)
			for i := range data {
				if profile == 1 {
					data[i] = 'A'
				} else {
					data[i] = pattern[(i+offset)%len(pattern)]
				}
			}
			return data
		}
		makeReader := func() (*Reader, *fixtureFeed) {
			source := &fixtureFeed{bytes: makeBytes(length, sourceStart), chunk: chunk, idle: idle, terminal: terminal}
			buffer := makeBytes(size, bufferStart)
			return &Reader{buf: buffer, rd: source, r: start, w: end, err: errs[sticky], lastByte: lastByte, lastRuneSize: lastRune}, source
		}
		render := func(r *Reader, s *fixtureFeed) string {
			return fmt.Sprintf("%d %d %d %d %d %s %s", r.r, r.w, errorID(r.err), r.lastByte,
				r.lastRuneSize, readerBytes(r.buf), readerBytes(s.requests))
		}
		show := func(b []byte) string {
			if b == nil {
				return "nil"
			}
			return readerBytes(b)
		}
		aliases := func(b, storage []byte) bool {
			for i := range storage {
				if len(b) != 0 && &b[0] == &storage[i] {
					return true
				}
			}
			return false
		}
		r, source := makeReader()
		var line []byte
		var prefix bool
		var lineError error
		linePanic := readerPanic(func() { line, prefix, lineError = r.ReadLine() })
		if len(line) > 0 && !aliases(line, r.buf) {
			t.Fatalf("row %d: ReadLine did not return a borrowed buffer", i)
		}
		prefixID := 0
		if prefix {
			prefixID = 1
		}
		readLine := fmt.Sprintf("%d %s %d %d %s", linePanic, show(line), prefixID, errorID(lineError), render(r, source))
		r, source = makeReader()
		var full [][]byte
		var final []byte
		var total int
		var fragError error
		fragPanic := readerPanic(func() { full, final, total, fragError = r.collectFragments(byte(delimiter)) })
		parts := make([]string, len(full))
		var joined bytes.Buffer
		for j, fragment := range full {
			if aliases(fragment, r.buf) {
				t.Fatalf("row %d: full fragment aliases input buffer", i)
			}
			parts[j] = show(fragment)
			joined.Write(fragment)
		}
		joined.Write(final)
		if total != joined.Len() || len(final) > 0 && !aliases(final, r.buf) {
			t.Fatalf("row %d: fragment length or final buffer identity differs", i)
		}
		fragment := fmt.Sprintf("%d %s %s %d %d %s", fragPanic, strings.Join(parts, ","),
			show(final), total, errorID(fragError), render(r, source))
		r, source = makeReader()
		var data []byte
		var bytesError error
		bytesPanic := readerPanic(func() { data, bytesError = r.ReadBytes(byte(delimiter)) })
		if bytesPanic != fragPanic || bytesError != fragError || !bytes.Equal(data, joined.Bytes()) || aliases(data, r.buf) {
			t.Fatalf("row %d: ReadBytes differs from owned fragment concatenation", i)
		}
		readBytes := fmt.Sprintf("%d %s %d %s", bytesPanic, show(data), errorID(bytesError), render(r, source))
		r, source = makeReader()
		var str string
		var stringError error
		stringPanic := readerPanic(func() { str, stringError = r.ReadString(byte(delimiter)) })
		if stringPanic != bytesPanic || stringError != bytesError || str != string(data) {
			t.Fatalf("row %d: ReadString differs from ReadBytes", i)
		}
		readString := fmt.Sprintf("%d %s %d %s", stringPanic, readerBytes([]byte(str)), errorID(stringError), render(r, source))
		fmt.Fprintln(&output, strings.Join([]string{readLine, fragment, readBytes, readString}, " | "))
	}
	if err := os.WriteFile(filepath.Join(dir, "output"), []byte(output.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
