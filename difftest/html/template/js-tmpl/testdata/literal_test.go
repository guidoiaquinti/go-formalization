package template

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanJSTmpl(t *testing.T) {
	input, err := os.Open(os.Getenv("GOLEAN_JS_TMPL_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	output, err := os.Create(os.Getenv("GOLEAN_JS_TMPL_OUTPUT"))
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
		start := context{state: stateJSTmplLit, jsCtx: jsCtxDivOp, element: elementScript}
		if mode == 1 {
			start.jsBraceDepth = []int{3}
		}
		got, n := tJSTmpl(start, input)
		status := 0
		switch {
		case got.err != nil:
			status = 3
			if got.err.ErrorCode != ErrPartialEscape || got.state != stateError ||
				got.element != elementNone || got.jsBraceDepth != nil {
				t.Fatalf("row %q: invalid escape error %v", rows.Text(), got)
			}
		case got.state == stateJS:
			status = 1
			expected := start
			expected.state = stateJS
			if len(got.jsBraceDepth) > mode {
				status = 2
				expected.jsBraceDepth = append(expected.jsBraceDepth, 0)
			}
			if !got.eq(expected) {
				t.Fatalf("row %q: invalid transition context %v", rows.Text(), got)
			}
		default:
			if !got.eq(start) {
				t.Fatalf("row %q: invalid continuation context %v", rows.Text(), got)
			}
		}
		if _, err := fmt.Fprintf(output, "%d %d %d\n", status, n, len(got.jsBraceDepth)); err != nil {
			t.Fatal(err)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
}
