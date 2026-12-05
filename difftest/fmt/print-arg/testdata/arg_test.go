package fmt_test

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strings"
	"testing"
)

func TestGoLeanFmtPrintArg(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_PRINT_ARG_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for i := 1; scanner.Scan(); i++ {
		input, output, found := strings.Cut(scanner.Text(), "|")
		if !found {
			t.Fatalf("case %d: missing Lean output", i)
		}
		var kind, sharp int
		var verb rune
		var word uint64
		if _, err := fmt.Sscan(input, &kind, &verb, &word, &sharp); err != nil {
			t.Fatal(err)
		}
		f := math.Float64frombits(word)
		args := []any{nil, word != 0, int(word), int8(word), int16(word), int32(word),
			int64(word), uint(word), uint8(word), uint16(word), uint32(word), word, uintptr(word),
			float32(f), f, complex(float32(f), 0), complex(f, 0), "é\xff", []byte(nil), (*int)(nil)}
		arg := args[kind]
		format := ":%"
		if sharp != 0 {
			format += "#"
		}
		want := fmt.Sprintf(format+string(verb), arg)
		got := fmt.GoLeanFmtPrintArg(arg, verb, sharp != 0)
		if got != want || output != fmt.Sprintf("%x", want) {
			t.Fatalf("case %d (%s): Go %q, Lean %s, expected %q", i, input, got, output, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
