package tabwriter

import (
	"bytes"
	"encoding/json"
	"os"
	"slices"
	"testing"
)

type lineWriteProbe struct{ calls [][]byte }

func (p *lineWriteProbe) Write(data []byte) (int, error) {
	p.calls = append(p.calls, bytes.Clone(data))
	return len(data), nil
}

func TestGoLeanWriteLines(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_TABWRITER_WRITE_LINES_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Align, Indent, Debug                     int
		Pad                                      byte
		TabWidth, Current, Pos, Start, Stop, End int
		Widths                                   []int
		Lines                                    [][]struct{ Size, Width int }
		Buffer                                   []byte
		Calls                                    [][]byte
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		probe := lineWriteProbe{}
		pad := tc.Pad
		w := Writer{output: &probe, buf: tc.Buffer, tabwidth: tc.TabWidth, widths: tc.Widths,
			cell: cell{size: tc.Current}, padbytes: [8]byte{pad, pad, pad, pad, pad, pad, pad, pad}}
		for _, line := range tc.Lines {
			cells := make([]cell, len(line))
			for j, c := range line {
				cells[j] = cell{size: c.Size, width: c.Width}
			}
			w.lines = append(w.lines, cells)
		}
		if tc.Align != 0 {
			w.flags |= AlignRight
		}
		if tc.Indent != 0 {
			w.flags |= TabIndent
		}
		if tc.Debug != 0 {
			w.flags |= Debug
		}
		if got := w.writeLines(tc.Pos, tc.Start, tc.Stop); got != tc.End ||
			!slices.EqualFunc(probe.calls, tc.Calls, bytes.Equal) {
			t.Fatalf("case %d: position %d, writes %x, want %d and %x", i, got, probe.calls, tc.End, tc.Calls)
		}
	}
}
