package scanner

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanScannerTokenText(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_SCANNER_TOKEN_TEXT_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	lines := bufio.NewScanner(file)
	for index := 1; lines.Scan(); index++ {
		input, lean, ok := strings.Cut(lines.Text(), "|")
		if !ok {
			t.Fatalf("case %d: missing Lean output", index)
		}
		fields := strings.Fields(input)
		numbers := make([]int, len(fields))
		for i, field := range fields {
			numbers[i], err = strconv.Atoi(field)
			if err != nil {
				t.Fatal(err)
			}
		}
		start, stop, seed, length := numbers[0], numbers[1], numbers[2], numbers[3]
		s := Scanner{tokPos: start, tokEnd: stop}
		for i := range length {
			s.srcBuf[i] = byte(seed + 17*i)
		}
		for _, b := range numbers[4:] {
			s.tokBuf.WriteByte(byte(b))
		}
		saved := s.tokBuf.String()
		expected := ""
		if start >= 0 {
			stop = max(start, stop)
			expected = saved + string(s.srcBuf[start:stop])
			if saved != "" {
				start, saved = stop, expected
			}
		}
		want := fmt.Sprintf("%d %d %x|%x", start, stop, expected, saved)
		result := s.TokenText()
		got := fmt.Sprintf("%d %d %x|%x", s.tokPos, s.tokEnd, result, s.tokBuf.String())
		repeat := s.TokenText()
		after := fmt.Sprintf("%d %d %x|%x", s.tokPos, s.tokEnd, repeat, s.tokBuf.String())
		if got != want || lean != want || after != want {
			t.Fatalf("case %d (%s): Go %q, repeated %q, Lean %q, want %q", index, input, got, after, lean, want)
		}
	}
	if err := lines.Err(); err != nil {
		t.Fatal(err)
	}
}
