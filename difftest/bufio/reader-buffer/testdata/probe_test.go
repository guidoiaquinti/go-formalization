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

func TestGoLeanReaderBuffer(t *testing.T) {
	dir := os.Getenv("GOLEAN_BUFIO_READER_BUFFER_DIR")
	data, err := os.ReadFile(filepath.Join(dir, "input"))
	if err != nil {
		t.Fatal(err)
	}
	errs := []error{nil, io.EOF, errFixtureSource, io.ErrNoProgress, ErrNegativeCount, ErrBufferFull}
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
		var size, start, end, sticky, lastByte, lastRune, request, length, chunk, idle, terminal int
		_, err := fmt.Sscan(row, &size, &start, &end, &sticky, &lastByte, &lastRune, &request, &length, &chunk, &idle, &terminal)
		if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		makeReader := func() (*Reader, *fixtureFeed) {
			source := &fixtureFeed{bytes: make([]byte, length), chunk: chunk, idle: idle, terminal: terminal}
			for i := range source.bytes {
				source.bytes[i] = byte(i + 128)
			}
			buffer := make([]byte, size)
			for i := range buffer {
				buffer[i] = byte(i)
			}
			return &Reader{buf: buffer, rd: source, r: start, w: end, err: errs[sticky], lastByte: lastByte, lastRuneSize: lastRune}, source
		}
		render := func(r *Reader, s *fixtureFeed) string {
			return fmt.Sprintf("%d %d %d %d %d %s %s", r.r, r.w, errorID(r.err), r.lastByte,
				r.lastRuneSize, readerBytes(r.buf), readerBytes(s.requests))
		}
		r, source := makeReader()
		filled := fmt.Sprintf("%d %s", readerPanic(r.fill), render(r, source))
		r, source = makeReader()
		readError := r.readErr()
		if readError != errs[sticky] || r.err != nil {
			t.Fatalf("row %d: readErr failed to return and clear the pending error", i)
		}
		readErr := fmt.Sprintf("%d %s", errorID(readError), render(r, source))
		r, source = makeReader()
		var view []byte
		var peekErr error
		peekPanic := readerPanic(func() { view, peekErr = r.Peek(request) })
		if len(view) != 0 && &view[0] != &r.buf[r.r] {
			t.Fatalf("row %d: Peek result does not alias current read position", i)
		}
		shown := "nil"
		if view != nil {
			shown = readerBytes(view)
		}
		peek := fmt.Sprintf("%d %s %d %s", peekPanic, shown, errorID(peekErr), render(r, source))
		r, source = makeReader()
		var count int
		var discardErr error
		discardPanic := readerPanic(func() { count, discardErr = r.Discard(request) })
		if 0 <= request && request <= end-start &&
			(count != request || discardErr != nil || len(source.requests) != 0) {
			t.Fatalf("row %d: buffered discard reached the source or failed", i)
		}
		discard := fmt.Sprintf("%d %d %d %s", discardPanic, count, errorID(discardErr), render(r, source))
		fmt.Fprintln(&output, strings.Join([]string{filled, readErr, peek, discard}, " | "))
	}
	if err := os.WriteFile(filepath.Join(dir, "output"), []byte(output.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
