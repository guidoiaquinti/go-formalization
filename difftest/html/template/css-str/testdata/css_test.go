package template

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanCSSStr(t *testing.T) {
	input, err := os.Open(os.Getenv("GOLEAN_CSSSTR_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	output, err := os.Create(os.Getenv("GOLEAN_CSSSTR_OUTPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer output.Close()
	rows := bufio.NewScanner(input)
	for rows.Scan() {
		fields := strings.Fields(rows.Text())
		mode, err := strconv.Atoi(fields[0])
		if err != nil {
			t.Fatal(err)
		}
		var input []byte
		for _, field := range fields[1:] {
			b, err := strconv.ParseUint(field, 10, 8)
			if err != nil {
				t.Fatal(err)
			}
			input = append(input, byte(b))
		}
		start := context{state: state(mode), element: elementStyle}
		got, n := tCSSStr(start, input)
		if got.err != nil {
			if got.err.ErrorCode != ErrPartialEscape || got.state != stateError || got.element != elementNone {
				t.Fatalf("row %q: invalid error context %v", rows.Text(), got)
			}
		} else if got.element != start.element {
			t.Fatalf("row %q: lost element in %v", rows.Text(), got)
		}
		if _, err := fmt.Fprintf(output, "%d %d %d\n", got.state, got.urlPart, n); err != nil {
			t.Fatal(err)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
}
