package scanner

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestGoLeanScannerDiagnostics(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_SCANNER_DIAGNOSTICS_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	stderr, err := os.CreateTemp("", "golean-scanner-stderr-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(stderr.Name())
	defer stderr.Close()
	original := os.Stderr
	os.Stderr = stderr
	defer func() { os.Stderr = original }()

	var offset int64
	scanner := bufio.NewScanner(file)
	for i := 1; scanner.Scan(); i++ {
		input, want, found := strings.Cut(scanner.Text(), "|")
		if !found {
			t.Fatalf("case %d: missing expected state", i)
		}
		var mode, callback, seed, size int
		var s Scanner
		if _, err := fmt.Sscan(input, &mode, &callback, &s.srcPos, &s.lastCharLen, &s.line, &s.column,
			&s.lastLineLen, &s.Position.Line, &s.Position.Column, &s.ErrorCount, &seed, &size); err != nil {
			t.Fatal(err)
		}
		if seed%2 != 0 {
			s.Filename = "\xffc"
		}
		if seed%3 != 0 {
			s.Position.Filename = "s\x80"
		}
		message := make([]byte, size)
		for j := range message {
			message[j] = byte(seed + 17*j)
		}
		var delivered []byte
		var called bool
		wantEnd, wantCount := s.srcPos-s.lastCharLen, s.ErrorCount+1
		if callback != 0 {
			s.Error = func(receiver *Scanner, msg string) {
				if called || receiver != &s || receiver.tokEnd != wantEnd || receiver.ErrorCount != wantCount {
					t.Fatalf("case %d: wrong state at callback entry", i)
				}
				called, delivered = true, []byte(msg)
			}
		}
		if mode == 0 {
			s.error(string(message))
		} else {
			s.errorf("number=%d, text=%s", s.line, message)
		}
		end, err := stderr.Seek(0, 1)
		if err != nil {
			t.Fatal(err)
		}
		if !called && end > offset {
			delivered = make([]byte, end-offset)
			if _, err := stderr.ReadAt(delivered, offset); err != nil {
				t.Fatal(err)
			}
		} else if called && end != offset {
			t.Fatalf("case %d: callback also wrote to stderr", i)
		}
		offset = end
		got := fmt.Sprintf("%d|%d|%t|%x", s.tokEnd, s.ErrorCount, called, delivered)
		if got != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s", i, input, got, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
