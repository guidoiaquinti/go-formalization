package regexp

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type inputsSource struct{ calls int }

func (s *inputsSource) ReadRune() (rune, int, error) { s.calls++; return 0, 0, io.EOF }

func TestGoLeanRegexpInputs(t *testing.T) {
	dir := os.Getenv("GOLEAN_REGEXP_INPUTS_DIR")
	data, err := os.ReadFile(filepath.Join(dir, "input"))
	if err != nil {
		t.Fatal(err)
	}
	source := new(inputsSource)
	var typedNil *inputsSource
	readers := []io.RuneReader{nil, source, typedNil}
	makeBytes := func(n int) []byte {
		if n < 0 {
			return nil
		}
		return make([]byte, n, n+1)
	}
	makeString := func(n int) string { return strings.Repeat("é", n) }
	id := func(value io.RuneReader) int {
		for i, r := range readers {
			if value == r {
				return i
			}
		}
		t.Fatal("unknown RuneReader identity")
		return -1
	}
	render := func(s *inputs) string {
		b := len(s.bytes.str)
		if s.bytes.str == nil {
			b = -1
		}
		end := 0
		if s.reader.atEOT {
			end = 1
		}
		return fmt.Sprintf("%d %d %d %d %d", b, len(s.string.str)/2, id(s.reader.r), s.reader.pos, end)
	}
	kind := func(s *inputs, result input) int {
		switch result {
		case &s.bytes:
			return 1
		case &s.string:
			return 2
		case &s.reader:
			return 3
		}
		t.Fatal("selector did not return an embedded input")
		return 0
	}
	var output strings.Builder
	for i, row := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		var oldBytes, oldString, oldReader, position, atEnd, by, tx, rd, byteLength, textLength int
		_, err := fmt.Sscan(row, &oldBytes, &oldString, &oldReader, &position, &atEnd, &by, &tx, &rd, &byteLength, &textLength)
		if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		state := inputs{bytes: inputBytes{str: makeBytes(oldBytes)}, string: inputString{str: makeString(oldString)},
			reader: inputReader{r: readers[oldReader], pos: position, atEOT: atEnd == 1}}
		cleared, inits, withBytes, withReader, withString := state, state, state, state, state
		slice, text, reader := makeBytes(by), makeString(tx), readers[rd]
		cleared.clear()
		initialized, n := inits.init(reader, slice, text)
		initKind := kind(&inits, initialized)
		expected := 2
		if reader != nil {
			expected = 3
		} else if slice != nil {
			expected = 1
		}
		if initKind != expected {
			t.Fatalf("row %d: init selected %d, want %d", i, initKind, expected)
		}
		gotBytes := kind(&withBytes, withBytes.newBytes(slice))
		if slice != nil && &slice[:1][0] != &withBytes.bytes.str[:1][0] {
			t.Fatalf("row %d: newBytes did not reuse the provided view", i)
		}
		gotReader := kind(&withReader, withReader.newReader(reader))
		if withReader.reader.r != reader || withReader.reader.pos != 0 || withReader.reader.atEOT {
			t.Fatalf("row %d: newReader did not initialize the reader state", i)
		}
		gotString := kind(&withString, withString.newString(text))
		if withString.string.str != text {
			t.Fatalf("row %d: newString modified the source text", i)
		}
		fmt.Fprintf(&output, "%s | %d %d %s | %d %s | %d %s | %d %s\n", render(&cleared),
			initKind, n, render(&inits), gotBytes, render(&withBytes), gotReader, render(&withReader),
			gotString, render(&withString))
	}
	if source.calls != 0 {
		t.Fatal("input configuration called ReadRune")
	}
	if err := os.WriteFile(filepath.Join(dir, "output"), []byte(output.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
