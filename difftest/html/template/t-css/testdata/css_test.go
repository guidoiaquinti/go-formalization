package template

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanTCSS(t *testing.T) {
	input, err := os.Open(os.Getenv("GOLEAN_TCSS_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	output, err := os.Create(os.Getenv("GOLEAN_TCSS_OUTPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer output.Close()
	rows := bufio.NewScanner(input)
	for rows.Scan() {
		fields := strings.Fields(rows.Text())
		var input []byte
		for _, field := range fields[1:] {
			b, err := strconv.ParseUint(field, 10, 8)
			if err != nil {
				t.Fatal(err)
			}
			input = append(input, byte(b))
		}
		start := context{state: stateCSS, element: elementStyle, urlPart: urlPartPreQuery}
		got, n := tCSS(start, input)
		expected := start
		expected.state = got.state
		if !got.eq(expected) || n < 0 || n > len(input) {
			t.Fatalf("row %q: invalid context %v or byte count %d", rows.Text(), got, n)
		}
		if _, err := fmt.Fprintf(output, "%d %d\n", got.state, n); err != nil {
			t.Fatal(err)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
}
