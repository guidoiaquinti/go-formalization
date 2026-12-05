package bufio

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

type constructorSource struct{ reads int }

func (s *constructorSource) Read([]byte) (int, error) {
	s.reads++
	return 0, io.EOF
}

func scannerConfigPanic(run func(), message string) (result int) {
	defer func() {
		if p := recover(); p != nil {
			if p != message {
				panic(p)
			}
			result = 1
		}
	}()
	run()
	return
}

func scannerConfigBytes(data []byte) string {
	xs := make([]string, len(data))
	for i, b := range data {
		xs[i] = strconv.Itoa(int(b))
	}
	return "[" + strings.Join(xs, ",") + "]"
}

func scannerConfigSlice(data []byte) string {
	if data == nil {
		return "nil"
	}
	return fmt.Sprintf("%d:%s", cap(data), scannerConfigBytes(data))
}

func TestGoLeanScannerConfig(t *testing.T) {
	dir := os.Getenv("GOLEAN_BUFIO_SCANNER_CONFIG_DIR")
	input, err := os.ReadFile(filepath.Join(dir, "input"))
	if err != nil {
		t.Fatal(err)
	}
	source := new(constructorSource)
	readers := [2]io.Reader{nil, source}
	splitCalls := 0
	splits := [4]SplitFunc{nil, ScanLines,
		func([]byte, bool) (int, []byte, error) { splitCalls++; return 0, nil, nil },
		func([]byte, bool) (int, []byte, error) { splitCalls++; return 1, []byte{1}, nil }}
	errors := [4]error{nil, io.EOF, errors.New("fixture error"), fmt.Errorf("wrapped: %w", io.EOF)}
	errorID := func(err error) int {
		for i, known := range errors {
			if err == known {
				return i
			}
		}
		t.Fatalf("unexpected error %v", err)
		return -1
	}
	render := func(s *Scanner) string {
		readerID, splitID := -1, -1
		for i, reader := range readers {
			if s.r == reader {
				readerID = i
			}
		}
		for i, split := range splits {
			if reflect.ValueOf(s.split).Pointer() == reflect.ValueOf(split).Pointer() {
				splitID = i
			}
		}
		called, done := 0, 0
		if s.scanCalled {
			called = 1
		}
		if s.done {
			done = 1
		}
		return fmt.Sprintf("%d %d %d %s %s %d %d %d %d %d %d", readerID, splitID, s.maxTokenSize,
			scannerConfigSlice(s.token), scannerConfigSlice(s.buf), s.start, s.end, errorID(s.err), s.empties, called, done)
	}
	makeSlice := func(capacity, length int) []byte {
		if capacity < 0 {
			return nil
		}
		data := make([]byte, capacity)
		for i := range data {
			data[i] = byte(i + 250)
		}
		return data[:length]
	}
	var output strings.Builder
	for i, row := range strings.Split(strings.TrimSpace(string(input)), "\n") {
		var reader, split, nextSplit, max, start, end, sticky, empties, called, done, oldCapacity,
			newCapacity, newLength, tokenCapacity, tokenLength int
		_, err := fmt.Sscan(row, &reader, &split, &nextSplit, &max, &start, &end, &sticky, &empties, &called, &done, &oldCapacity,
			&newCapacity, &newLength, &tokenCapacity, &tokenLength)
		if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		constructed := NewScanner(readers[reader])
		if constructed == nil || constructed == NewScanner(readers[reader]) {
			t.Fatalf("row %d: NewScanner did not allocate a fresh scanner", i)
		}
		if constructed.r != readers[reader] || constructed.maxTokenSize != MaxScanTokenSize ||
			reflect.ValueOf(constructed.split).Pointer() != reflect.ValueOf(ScanLines).Pointer() {
			t.Fatalf("row %d: NewScanner did not install its defaults", i)
		}
		s := Scanner{r: readers[reader], split: splits[split], maxTokenSize: 8192, token: makeSlice(tokenCapacity, tokenLength),
			buf: makeSlice(oldCapacity, oldCapacity), start: start, end: end, err: errors[sticky], empties: empties,
			scanCalled: called == 1, done: done == 1}
		initial := render(&s)
		buffered := s
		buf := makeSlice(newCapacity, newLength)
		bufferPanic := scannerConfigPanic(func() { buffered.Buffer(buf, max) }, "Buffer called after Scan")
		if bufferPanic != called || called == 1 && render(&buffered) != initial {
			t.Fatalf("row %d: Buffer failed to reject started configuration atomically", i)
		}
		if called == 0 && cap(buf) > 0 && &buffered.buf[0] != &buf[:cap(buf)][0] {
			t.Fatalf("row %d: Buffer did not reuse supplied storage", i)
		}
		changedSplit := s
		splitPanic := scannerConfigPanic(func() { changedSplit.Split(splits[nextSplit]) }, "Split called after Scan")
		if splitPanic != called || called == 1 && render(&changedSplit) != initial {
			t.Fatalf("row %d: Split failed to reject started configuration atomically", i)
		}
		token := s.Bytes()
		withBytes := scannerConfigSlice(token)
		text := s.Text()
		if text != string(token) || len(token) != 0 && &token[0] != &s.token[0] {
			t.Fatalf("row %d: Bytes and Text diverge or Bytes did not borrow the token", i)
		}
		if len(token) > 0 {
			old := text[0]
			token[0] ^= 0xff
			if text[0] != old || s.token[0] == old {
				t.Fatalf("row %d: Text did not retain the pre-mutation value", i)
			}
			token[0] = old
		}
		gotError := errorID(s.Err())
		expectedError := sticky
		if sticky == 1 {
			expectedError = 0
		}
		if gotError != expectedError {
			t.Fatalf("row %d: Err got %d, want %d", i, gotError, expectedError)
		}
		fmt.Fprintf(&output, "%s | %d %s | %d %s | %s | %s | %d\n", render(constructed),
			bufferPanic, render(&buffered), splitPanic, render(&changedSplit), withBytes, scannerConfigBytes([]byte(text)), gotError)
	}
	if source.reads != 0 || splitCalls != 0 {
		t.Fatal("scanner configuration or accessors invoked a callback")
	}
	if err := os.WriteFile(filepath.Join(dir, "output"), []byte(output.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
