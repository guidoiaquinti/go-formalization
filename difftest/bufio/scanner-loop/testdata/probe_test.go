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

var errFixtureScan = errors.New("fixture scanner error")

type fixtureScanSource struct {
	data                  []byte
	chunk, idle, terminal int
	requests              []byte
}

func (s *fixtureScanSource) Read(p []byte) (int, error) {
	s.requests = append(s.requests, byte(len(p)))
	if s.idle > 0 {
		s.idle--
		return 0, nil
	}
	if len(s.data) == 0 {
		switch s.terminal {
		case 3:
			return 0, nil
		case 4:
			return -1, nil
		case 5:
			return len(p) + 1, nil
		}
	}
	n := copy(p[:min(s.chunk, len(p))], s.data)
	s.data = s.data[n:]
	if len(s.data) == 0 {
		switch {
		case s.terminal == 2:
			return n, errFixtureScan
		case s.terminal == 1 || n == 0:
			return n, io.EOF
		}
	}
	return n, nil
}

func scanFixtureBytes(data []byte) string {
	xs := make([]string, len(data))
	for i, b := range data {
		xs[i] = strconv.Itoa(int(b))
	}
	return "[" + strings.Join(xs, ",") + "]"
}

func scanFixtureSlice(data []byte) string {
	if data == nil {
		return "nil"
	}
	return fmt.Sprintf("%d:%s", cap(data), scanFixtureBytes(data))
}

func scanFixtureFlag(b bool) int {
	if b {
		return 1
	}
	return 0
}

func scanFixtureCall(s *Scanner) (result int) {
	defer func() {
		if p := recover(); p != nil {
			if p != "bufio.Scan: too many empty tokens without progressing" {
				panic(p)
			}
			result = 2
		}
	}()
	return scanFixtureFlag(s.Scan())
}

func TestGoLeanScannerLoop(t *testing.T) {
	dir := os.Getenv("GOLEAN_BUFIO_SCANNER_LOOP_DIR")
	input, err := os.ReadFile(filepath.Join(dir, "input"))
	if err != nil {
		t.Fatal(err)
	}
	errs := []error{nil, io.EOF, errFixtureScan, ErrTooLong, ErrNegativeAdvance, ErrAdvanceTooFar, ErrBadReadCount, io.ErrNoProgress, ErrFinalToken}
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
		var capacity, start, end, maximum, sticky, empties, called, done, length, chunk, idle, terminal, split, advance, newError, profile int
		_, err := fmt.Sscan(row, &capacity, &start, &end, &maximum, &sticky, &empties, &called, &done,
			&length, &chunk, &idle, &terminal, &split, &advance, &newError, &profile)
		if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		makeData := func(n int) []byte {
			if n < 0 {
				return nil
			}
			pattern := []byte{65, 10, 66, 13, 10, 67, 255, 68}
			data := make([]byte, n)
			for i := range data {
				data[i] = 'A'
				if profile != 0 {
					data[i] = pattern[i%len(pattern)]
				}
			}
			return data
		}
		source := &fixtureScanSource{data: makeData(length), chunk: chunk, idle: idle, terminal: terminal}
		var splitCalls []string
		splitFunc := func(data []byte, eof bool) (int, []byte, error) {
			splitCalls = append(splitCalls, fmt.Sprintf("%d:%s", scanFixtureFlag(eof), scanFixtureBytes(data)))
			switch split {
			case 0:
				return ScanLines(data, eof)
			case 1:
				return 0, nil, nil
			case 2:
				return 0, []byte{255}, ErrFinalToken
			case 3:
				return 0, nil, ErrFinalToken
			case 4:
				return 0, nil, errFixtureScan
			case 5:
				return -1, nil, nil
			case 6:
				return len(data) + 1, nil, nil
			case 7:
				return 0, []byte{}, nil
			default:
				if len(data) != 0 {
					return 1, data[:1], nil
				}
				return 0, nil, nil
			}
		}
		s := Scanner{r: source, split: splitFunc, buf: makeData(capacity), token: []byte{250}, maxTokenSize: maximum,
			start: start, end: end, err: errs[sticky], empties: empties, scanCalled: called == 1, done: done == 1}
		advanceState, errorState := s, s
		got := scanFixtureCall(&s)
		if done == 1 && (got != 0 || len(source.requests) != 0 || len(splitCalls) != 0) {
			t.Fatalf("row %d: completed scanner performed work", i)
		}
		advanced := advanceState.advance(advance)
		if advance >= 0 && advance <= end-start && (!advanced || advanceState.start != start+advance) {
			t.Fatalf("row %d: legal advance did not consume requested bytes", i)
		}
		errorState.setErr(errs[newError])
		if sticky > 1 && errorState.err != errs[sticky] {
			t.Fatalf("row %d: non-EOF scanner error was overwritten", i)
		}
		fmt.Fprintf(&output, "%d %s %s %d %d %d %d %d %d %s %s | %d %d %d | %d\n", got,
			scanFixtureSlice(s.token), scanFixtureSlice(s.buf), s.start, s.end, errorID(s.err), s.empties,
			scanFixtureFlag(s.scanCalled), scanFixtureFlag(s.done), scanFixtureBytes(source.requests),
			strings.Join(splitCalls, ","), scanFixtureFlag(advanced), advanceState.start, errorID(advanceState.err),
			errorID(errorState.err))
	}
	if err := os.WriteFile(filepath.Join(dir, "output"), []byte(output.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
