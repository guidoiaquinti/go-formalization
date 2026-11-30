package template

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanTJS(t *testing.T) {
	input, err := os.Open(os.Getenv("GOLEAN_TJS_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	output, err := os.Create(os.Getenv("GOLEAN_TJS_OUTPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer output.Close()
	rows := bufio.NewScanner(input)
	for rows.Scan() {
		fields := strings.Fields(rows.Text())
		prior, err := strconv.Atoi(fields[0])
		if err != nil {
			t.Fatal(err)
		}
		stack, err := strconv.Atoi(fields[1])
		if err != nil {
			t.Fatal(err)
		}
		var input []byte
		for _, field := range fields[2:] {
			b, err := strconv.ParseUint(field, 10, 8)
			if err != nil {
				t.Fatal(err)
			}
			input = append(input, byte(b))
		}
		start := context{state: stateJS, jsCtx: jsCtx(prior), element: elementScript}
		if stack >= 0 {
			start.jsBraceDepth = []int{stack}
		}
		got, n := tJS(start, input)
		if got.err != nil {
			if got.err.ErrorCode != ErrSlashAmbig || got.state != stateError {
				t.Fatalf("row %q: invalid diagnostic %v", rows.Text(), got)
			}
		} else if got.element != start.element {
			t.Fatalf("row %q: lost element in %v", rows.Text(), got)
		}
		depth := -1
		if len(got.jsBraceDepth) != 0 {
			depth = got.jsBraceDepth[0]
		}
		if _, err := fmt.Fprintf(output, "%d %d %d %d\n", got.state, got.jsCtx, depth, n); err != nil {
			t.Fatal(err)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
}
