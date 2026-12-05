package tabwriter

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"runtime"
	"slices"
	"testing"
)

type outputProbe struct {
	writes       [][]byte
	mode, failAt int
	failure      error
}

func (p *outputProbe) Write(data []byte) (int, error) {
	p.writes = append(p.writes, bytes.Clone(data))
	if len(p.writes) == p.failAt {
		switch p.mode {
		case 1:
			return len(data) - 1, nil
		case 2:
			return len(data) + 1, nil
		case 3:
			return len(data) - 1, p.failure
		}
	}
	return len(data), nil
}

func TestGoLeanOutput(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_TABWRITER_OUTPUT_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Op, Mode, FailAt, Value, Width, Text, Cell, Code int
		Tabs                                             bool
		Data                                             []byte
		Writes                                           [][]byte
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	failure := errors.New("injected destination error")
	for i, tc := range cases {
		probe := outputProbe{mode: tc.Mode, failAt: tc.FailAt, failure: failure}
		pad := byte(tc.Value)
		w := Writer{output: &probe, tabwidth: tc.Width,
			padbytes: [8]byte{pad, pad, pad, pad, pad, pad, pad, pad}}
		result := func() (panicValue any) {
			defer func() { panicValue = recover() }()
			switch tc.Op {
			case 0:
				w.write0(tc.Data)
			case 1:
				w.writeN(tc.Data, tc.Value)
			case 2:
				w.writePadding(tc.Text, tc.Cell, tc.Tabs)
			}
			return nil
		}()
		valid := false
		switch tc.Code {
		case 0:
			valid = result == nil
		case 1:
			e, ok := result.(osError)
			valid = ok && e.err == io.ErrShortWrite
		case 2:
			e, ok := result.(osError)
			valid = ok && e.err == failure
		case 3:
			_, valid = result.(runtime.Error)
		case 4:
			valid = result == "internal error"
		}
		if !valid || !slices.EqualFunc(probe.writes, tc.Writes, bytes.Equal) {
			t.Fatalf("case %d op %d: panic=%v writes=%x, want code %d writes=%x", i, tc.Op, result, probe.writes, tc.Code, tc.Writes)
		}
	}
}
