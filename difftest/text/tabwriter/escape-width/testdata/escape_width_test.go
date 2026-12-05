package tabwriter

import (
	"encoding/json"
	"os"
	"testing"
)

func TestGoLeanEscapeWidth(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_TABWRITER_ESCAPE_WIDTH_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	type state struct {
		Width, Pos int
		Closer     byte
	}
	var cases []struct {
		Input       state
		Buffer      []byte
		Strip       bool
		Update, End *state
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		for _, operation := range []struct {
			name string
			call func(*Writer)
			want *state
		}{
			{"updateWidth", (*Writer).updateWidth, tc.Update},
			{"endEscape", (*Writer).endEscape, tc.End},
		} {
			writer := Writer{buf: tc.Buffer, pos: tc.Input.Pos, endChar: tc.Input.Closer}
			writer.cell.width = tc.Input.Width
			if tc.Strip {
				writer.flags = StripEscape
			}
			panicked := func() (panicked bool) {
				defer func() { panicked = recover() != nil }()
				operation.call(&writer)
				return false
			}()
			got := state{writer.cell.width, writer.pos, writer.endChar}
			if operation.want == nil {
				if !panicked || got != tc.Input {
					t.Fatalf("case %d %s: panic=%v state=%+v, want panic and unchanged state", i, operation.name, panicked, got)
				}
			} else if panicked || got != *operation.want {
				t.Fatalf("case %d %s: panic=%v state=%+v, want %+v", i, operation.name, panicked, got, *operation.want)
			}
		}
	}
}
