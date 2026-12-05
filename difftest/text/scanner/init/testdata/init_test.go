package scanner

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

type initReader struct{ calls int }

func (r *initReader) Read([]byte) (int, error) {
	r.calls++
	return 0, io.EOF
}

func TestGoLeanScannerInit(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_SCANNER_INIT_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for i := 1; scanner.Scan(); i++ {
		input, want, found := strings.Cut(scanner.Text(), "|")
		if !found {
			t.Fatalf("case %d: missing state", i)
		}
		var s Scanner
		var seed, hasError, hasIdent, source int
		if _, err := fmt.Sscan(input, &seed, &s.srcPos, &s.srcEnd, &s.srcBufOffset, &s.line,
			&s.column, &s.lastLineLen, &s.lastCharLen, &s.tokPos, &s.tokEnd, &s.ch, &hasError,
			&s.ErrorCount, &s.Mode, &s.Whitespace, &hasIdent, &s.Offset, &s.Line, &s.Column, &source); err != nil {
			t.Fatalf("case %d: %v", i, err)
		}
		sample := func(j int) byte { return byte(seed + 17*j) }
		s.Filename = string([]byte{sample(3), sample(4)})
		s.srcBuf[0], s.srcBuf[1], s.srcBuf[len(s.srcBuf)-1] = sample(0), sample(23), sample(24)
		s.tokBuf.Write([]byte{sample(17), sample(18), sample(19)})
		calls := 0
		if hasError == 1 {
			s.Error = func(*Scanner, string) { t.Fatalf("case %d: unexpected error callback", i) }
		}
		if hasIdent == 1 {
			s.IsIdentRune = func(ch rune, index int) bool {
				calls++
				return ch == 'a' && index == 2
			}
		}
		var old, newReader initReader
		s.src = &old
		readers := []io.Reader{&old, &newReader, nil}
		if got := s.Init(readers[source]); got != &s || old.calls != 0 || newReader.calls != 0 || calls != 0 {
			t.Fatalf("case %d: Init must return the receiver without reading or invoking callbacks", i)
		}
		if (hasIdent == 1 && (s.IsIdentRune == nil || !s.IsIdentRune('a', 2) || s.IsIdentRune('b', 2) || calls != 2)) ||
			(hasIdent == 0 && s.IsIdentRune != nil) {
			t.Fatalf("case %d: changed identifier predicate", i)
		}
		if s.src != readers[source] || s.Error != nil {
			t.Fatalf("case %d: wrong source or error handler", i)
		}
		if len(s.Filename) != 2 || s.tokBuf.Len() != 3 {
			t.Fatalf("case %d: changed retained buffer length", i)
		}
		tok := s.tokBuf.Bytes()
		got := fmt.Sprint(source, " ", s.srcBuf[0], " ", s.srcPos, " ", s.srcEnd, " ", s.srcBufOffset,
			" ", s.line, " ", s.column, " ", s.lastLineLen, " ", s.lastCharLen, " ", s.tokPos,
			" ", s.tokEnd, " ", s.ch, " 0 ", s.ErrorCount, " ", s.Mode, " ", s.Whitespace, " ", hasIdent,
			" ", s.Offset, " ", s.Line, " ", s.Column, " ", s.Filename[0], " ", s.Filename[1],
			" ", tok[0], " ", tok[1], " ", tok[2], " ", s.srcBuf[1], " ", s.srcBuf[len(s.srcBuf)-1])
		if got != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s", i, input, got, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
