package bufio

import (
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
		default:
			panic(p)
		}
	}()
	run()
	return
}

func TestGoLeanReaderRunes(t *testing.T) {
	dir := os.Getenv("GOLEAN_BUFIO_READER_RUNES_DIR")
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
		var size, start, end, sticky, lastByte, lastRune, delimiter, length, chunk, idle, terminal, bufferStart, sourceStart int
		_, err := fmt.Sscan(row, &size, &start, &end, &sticky, &lastByte, &lastRune, &delimiter, &length, &chunk, &idle, &terminal, &bufferStart, &sourceStart)
		if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		makeBytes := func(n, offset int) []byte {
			pattern := []byte{65, 194, 162, 226, 130, 172, 240, 159, 146, 169, 255, 224, 128, 237, 160, 128}
			data := make([]byte, n)
			for i := range data {
				data[i] = pattern[(i+offset)%len(pattern)]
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
		r, source := makeReader()
		var value rune
		var width int
		var runeError error
		runePanic := readerPanic(func() { value, width, runeError = r.ReadRune() })
		readRune := fmt.Sprintf("%d %d %d %d %s", runePanic, value, width, errorID(runeError), render(r, source))
		if width > 0 {
			calls := len(source.requests)
			if err := r.UnreadRune(); err != nil {
				t.Fatalf("row %d: UnreadRune after ReadRune = %v", i, err)
			}
			replayed, replayedWidth, err := r.ReadRune()
			if err != nil || replayed != value || replayedWidth != width {
				t.Fatalf("row %d: unread rune replay differs after %d source calls", i, calls)
			}
		} else if start == end && sticky != 0 && (runeError != errs[sticky] || r.err != nil || len(source.requests) != 0) {
			t.Fatalf("row %d: ReadRune did not report and clear a pending error", i)
		}
		r, source = makeReader()
		unreadError := r.UnreadRune()
		if lastRune < 0 && unreadError != ErrInvalidUnreadRune {
			t.Fatalf("row %d: UnreadRune accepted an invalid rune marker", i)
		}
		unread := fmt.Sprintf("%d %s", errorID(unreadError), render(r, source))
		r, source = makeReader()
		var line []byte
		var sliceError error
		slicePanic := readerPanic(func() { line, sliceError = r.ReadSlice(byte(delimiter)) })
		if len(line) > 0 && &line[0] != &r.buf[r.r-len(line)] {
			t.Fatalf("row %d: ReadSlice did not alias the consumed buffer interval", i)
		}
		if end > start && r.buf[start] == byte(delimiter) && len(source.requests) == 0 &&
			(len(line) != 1 || sliceError != nil) {
			t.Fatalf("row %d: ReadSlice did not stop at delimiter in first position", i)
		}
		shown := "nil"
		if line != nil {
			shown = readerBytes(line)
		}
		slice := fmt.Sprintf("%d %s %d %s", slicePanic, shown, errorID(sliceError), render(r, source))
		fmt.Fprintln(&output, strings.Join([]string{readRune, unread, slice}, " | "))
	}
	if err := os.WriteFile(filepath.Join(dir, "output"), []byte(output.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
