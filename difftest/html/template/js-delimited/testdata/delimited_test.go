package template

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanJSDelimited(t *testing.T) {
	input, err := os.Open(os.Getenv("GOLEAN_JS_DELIMITED_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	output, err := os.Create(os.Getenv("GOLEAN_JS_DELIMITED_OUTPUT"))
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
		start := context{state: []state{stateJSDqStr, stateJSSqStr, stateJSRegexp}[mode], element: elementScript}
		got, n := tJSDelimited(start, input)
		status := 0
		switch {
		case got.err != nil:
			switch got.err.ErrorCode {
			case ErrPartialEscape:
				status = 2
			case ErrPartialCharset:
				status = 3
			default:
				t.Fatalf("row %q: unexpected error %v", rows.Text(), got.err)
			}
			if got.state != stateError || got.element != elementNone {
				t.Fatalf("row %q: invalid error context %v", rows.Text(), got)
			}
		case got.state == stateJS:
			status = 1
			if got.jsCtx != jsCtxDivOp || got.element != start.element {
				t.Fatalf("row %q: invalid closing context %v", rows.Text(), got)
			}
		default:
			if !got.eq(start) {
				t.Fatalf("row %q: invalid continuation context %v", rows.Text(), got)
			}
		}
		if _, err := fmt.Fprintf(output, "%d %d\n", status, n); err != nil {
			t.Fatal(err)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
}
