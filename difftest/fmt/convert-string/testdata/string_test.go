package fmt_test

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanFmtConvertString(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_CONVERT_STRING_CASES"))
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
		var verb rune
		var limit int
		if _, err := fmt.Sscan(input, &verb, &limit); err != nil {
			t.Fatal(err)
		}
		fields := strings.Fields(input)[2:]
		data := make([]byte, len(fields))
		for j, field := range fields {
			b, err := strconv.ParseUint(field, 10, 8)
			if err != nil {
				t.Fatal(err)
			}
			data[j] = byte(b)
		}
		text := string(data)
		got := fmt.GoLeanFmtConvertString(text, verb, limit)
		if got != output {
			t.Fatalf("case %d (%s): Go %s, Lean %s", i, input, got, output)
		}
		// Formatted scanning applies width after its whitespace handling.
		// Compare with the public path when either limit cannot truncate input.
		if limit > len(text) && strings.ContainsRune("svqxX", verb) {
			var value string
			_, err := fmt.Sscanf(text, "%"+string(verb), &value)
			want := fmt.Sprintf("ok,%x", value)
			if err != nil {
				want = fmt.Sprintf("err,%x", err.Error())
			}
			if got != want {
				t.Fatalf("case %d (%s): direct %s, public %s", i, input, got, want)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
