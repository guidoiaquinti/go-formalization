package scanner

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanScannerPos(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_SCANNER_POS_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	cases := bufio.NewScanner(file)
	for i := 1; cases.Scan(); i++ {
		input, want, ok := strings.Cut(cases.Text(), "|")
		if !ok {
			t.Fatalf("case %d: missing expected position", i)
		}
		words := strings.Fields(input)
		numbers := make([]int, len(words))
		for j, word := range words {
			numbers[j], err = strconv.Atoi(word)
			if err != nil {
				t.Fatalf("case %d: %v", i, err)
			}
		}
		var filename strings.Builder
		for _, b := range numbers[6:] {
			filename.WriteByte(byte(b))
		}
		s := Scanner{Position: Position{Filename: filename.String()}, srcBufOffset: numbers[0], srcPos: numbers[1],
			lastCharLen: numbers[2], line: numbers[3], column: numbers[4], lastLineLen: numbers[5]}
		position := s.Pos()
		var got strings.Builder
		fmt.Fprintf(&got, "%d %d %d", position.Offset, position.Line, position.Column)
		for j := range len(position.Filename) {
			fmt.Fprintf(&got, " %d", position.Filename[j])
		}
		if got.String() != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s", i, input, got.String(), want)
		}
	}
	if err := cases.Err(); err != nil {
		t.Fatal(err)
	}
}
