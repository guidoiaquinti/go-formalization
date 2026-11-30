package jsonwire

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

type numberScanFixture struct {
	Input string
	Cut   int
	Want  string
}

func scanError(err error) string {
	switch {
	case err == nil:
		return "ok"
	case err == io.ErrUnexpectedEOF:
		return "eof"
	case strings.HasPrefix(err.Error(), "invalid character ") && strings.HasSuffix(err.Error(), " in number (expecting digit)"):
		return "invalid"
	default:
		return "unexpected error: " + err.Error()
	}
}

func scanOutput(n int, state ConsumeNumberState, err error) string {
	return fmt.Sprintf("%d %d %s", n, state, scanError(err))
}

func TestGoLeanNumberScan(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JSONWIRE_NUMBER_SCAN"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for {
		var c numberScanFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				return
			}
			t.Fatal(err)
		}
		raw := []byte(c.Input)
		size, simpleErr := ConsumeNumber(raw)
		full := scanOutput(ConsumeNumberResumable(raw, 0, consumeNumberInit))
		n, state, prefixErr := ConsumeNumberResumable(raw[:c.Cut], 0, consumeNumberInit)
		resumed := "-"
		if prefixErr == io.ErrUnexpectedEOF || prefixErr == nil && n == c.Cut {
			resumed = scanOutput(ConsumeNumberResumable(raw, n, state))
		}
		got := fmt.Sprintf("%d|%d %s|%s|%s|%s", ConsumeSimpleNumber(raw), size, scanError(simpleErr),
			full, scanOutput(n, state, prefixErr), resumed)
		if got != c.Want {
			t.Fatalf("input %q, cut %d: Go got %q, want %q", c.Input, c.Cut, got, c.Want)
		}
	}
}
