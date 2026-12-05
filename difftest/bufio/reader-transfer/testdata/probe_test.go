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
		case errNegativeWrite:
			id = 3
		default:
			panic(p)
		}
	}()
	run()
	return
}

type fixtureDestination struct {
	plans  []int
	writes []string
}

func (w *fixtureDestination) Write(data []byte) (int, error) {
	w.writes = append(w.writes, readerBytes(data))
	mode := 0
	if len(w.plans) > 0 {
		mode = w.plans[0]
		w.plans = w.plans[1:]
	}
	switch mode {
	case 1:
		return min(len(data), max(1, len(data)/2)), nil
	case 2:
		return len(data) / 2, errFixtureSource
	case 3:
		return len(data), errFixtureSource
	case 4:
		return 0, errFixtureSource
	case 5:
		return -1, nil
	default:
		return len(data), nil
	}
}

type writerToFeed struct {
	*fixtureFeed
	want      io.Writer
	n         int64
	err       error
	delegated *int
}

func (r *writerToFeed) WriteTo(w io.Writer) (int64, error) {
	if w != r.want {
		panic("WriterTo received the wrong destination")
	}
	*r.delegated = 1
	return r.n, r.err
}

type readerFromDestination struct {
	*fixtureDestination
	want      io.Reader
	n         int64
	err       error
	delegated *int
}

func (w *readerFromDestination) ReadFrom(r io.Reader) (int64, error) {
	if r != w.want {
		panic("ReaderFrom received the wrong source")
	}
	*w.delegated = 2
	return w.n, w.err
}

func TestGoLeanReaderTransfer(t *testing.T) {
	dir := os.Getenv("GOLEAN_BUFIO_READER_TRANSFER_DIR")
	input, err := os.ReadFile(filepath.Join(dir, "input"))
	if err != nil {
		t.Fatal(err)
	}
	errs := []error{nil, io.EOF, errFixtureSource, io.ErrNoProgress}
	errorID := func(err error) int {
		for i, known := range errs {
			if err == known {
				return i
			}
		}
		t.Fatalf("unexpected error %v", err)
		return -1
	}
	var output strings.Builder
	for i, row := range strings.Split(strings.TrimSpace(string(input)), "\n") {
		var size, start, end, sticky, length, chunk, idle, terminal, writerTo, readerFrom, delegateCount, delegateError int
		plans := [5]int{}
		_, err := fmt.Sscan(row, &size, &start, &end, &sticky, &length, &chunk, &idle, &terminal, &writerTo, &readerFrom,
			&delegateCount, &delegateError, &plans[0], &plans[1], &plans[2], &plans[3], &plans[4])
		if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		run := func(transfer bool) string {
			source := &fixtureFeed{bytes: make([]byte, length), chunk: chunk, idle: idle, terminal: terminal}
			for i := range source.bytes {
				source.bytes[i] = byte(i + 128)
			}
			destination := &fixtureDestination{plans: plans[:]}
			delegated := 0
			var rd io.Reader = source
			var wr io.Writer = destination
			if writerTo == 1 {
				rd = &writerToFeed{fixtureFeed: source, n: int64(delegateCount), err: errs[delegateError], delegated: &delegated}
			}
			if readerFrom == 1 {
				wr = &readerFromDestination{fixtureDestination: destination, want: rd, n: int64(delegateCount), err: errs[delegateError], delegated: &delegated}
			}
			if capable, ok := rd.(*writerToFeed); ok {
				capable.want = wr
			}
			buffer := make([]byte, size)
			for i := range buffer {
				buffer[i] = byte(i)
			}
			r := &Reader{buf: buffer, rd: rd, r: start, w: end, err: errs[sticky], lastByte: 65, lastRuneSize: 1}
			var n int64
			var err error
			panicID := readerPanic(func() {
				if transfer {
					n, err = r.WriteTo(wr)
				} else {
					n, err = r.writeBuf(wr)
				}
			})
			if !transfer && plans[0] == 5 && (panicID != 3 || start != r.r) {
				t.Fatalf("row %d: negative writer count did not panic before moving the cursor", i)
			}
			if transfer && start == end && writerTo == 1 && delegated != 1 {
				t.Fatalf("row %d: source WriterTo did not take precedence", i)
			}
			return fmt.Sprintf("%d %d %d %d %d %d %d %d %s %s %s %d", panicID, n, errorID(err), r.r, r.w, errorID(r.err),
				r.lastByte, r.lastRuneSize, readerBytes(r.buf), readerBytes(source.requests), strings.Join(destination.writes, ","), delegated)
		}
		fmt.Fprintf(&output, "%s | %s\n", run(true), run(false))
	}
	if err := os.WriteFile(filepath.Join(dir, "output"), []byte(output.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
