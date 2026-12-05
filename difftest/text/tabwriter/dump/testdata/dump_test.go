package tabwriter

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"slices"
	"testing"
)

func TestGoLeanDump(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_TABWRITER_DUMP_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Buffer, Want []byte
		Lines        [][]int
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if os.Getenv("GOLEAN_TABWRITER_DUMP_CHILD") == "1" {
		for i, tc := range cases {
			lines := make([][]cell, len(tc.Lines))
			for j, line := range tc.Lines {
				for _, size := range line {
					lines[j] = append(lines[j], cell{size: size, width: 99, htab: true})
				}
			}
			w := Writer{buf: bytes.Clone(tc.Buffer), lines: lines}
			w.dump()
			if !bytes.Equal(w.buf, tc.Buffer) || !slices.EqualFunc(w.lines, tc.Lines, func(actual []cell, sizes []int) bool {
				return slices.EqualFunc(actual, sizes, func(c cell, n int) bool {
					return c == (cell{size: n, width: 99, htab: true})
				})
			}) {
				t.Fatalf("case %d: dump changed state", i)
			}
		}
		return
	}
	child := exec.Command(os.Args[0], "-test.run=^TestGoLeanDump$")
	child.Env = append(os.Environ(), "GOLEAN_TABWRITER_DUMP_CHILD=1")
	var output bytes.Buffer
	child.Stderr = &output
	if stdout, err := child.Output(); err != nil {
		t.Fatalf("dump subprocess: %v\n%s", err, stdout)
	}
	for i, tc := range cases {
		got := output.Next(len(tc.Want))
		if !bytes.Equal(got, tc.Want) {
			t.Fatalf("case %d dump output %q, want %q", i, got, tc.Want)
		}
	}
	if output.Len() != 0 {
		t.Fatalf("unexpected trailing dump output: %d bytes", output.Len())
	}
}
