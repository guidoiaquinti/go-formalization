package comment

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestGoLeanIndent(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_DOC_INDENT_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Input struct{ Lines [][]byte }
		Want  string
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for i, c := range cases {
		var lines []string
		if c.Input.Lines != nil {
			lines = make([]string, len(c.Input.Lines), len(c.Input.Lines)+3)
			for j, l := range c.Input.Lines {
				lines[j] = string(l)
			}
		}
		inputStorage := lines[:cap(lines)]
		original := slices.Clone(inputStorage)
		output := unindent(lines)
		if !slices.Equal(inputStorage, original) {
			t.Fatalf("case %d: changed input", i)
		}
		var row strings.Builder
		if output == nil {
			row.WriteString("nil")
		} else {
			fmt.Fprintf(&row, "slice %d %d", cap(output), len(output))
			for _, line := range output {
				fmt.Fprintf(&row, " %d", len(line))
				for j := range len(line) {
					fmt.Fprintf(&row, " %d", line[j])
				}
			}
			for j := range output[:cap(output)] {
				output[:cap(output)][j] = "changed output slot"
			}
			if !slices.Equal(inputStorage, original) {
				t.Fatalf("case %d: output aliases input", i)
			}
		}
		if got := row.String(); got != c.Want {
			t.Fatalf("case %d, input %q: Go = %q, want %q", i, lines, got, c.Want)
		}
	}
}
