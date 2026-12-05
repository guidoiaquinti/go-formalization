package tabwriter

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"slices"
	"testing"
)

type flushProbe struct {
	calls        [][]byte
	mode, failAt int
	injected     error
}

func (p *flushProbe) Write(data []byte) (int, error) {
	p.calls = append(p.calls, bytes.Clone(data))
	if len(p.calls) == p.failAt {
		switch p.mode {
		case 1:
			return len(data) - 1, nil
		case 2:
			return len(data) - 1, p.injected
		}
	}
	return len(data), nil
}

func TestGoLeanFlush(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_TABWRITER_FLUSH_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	type state struct{ Length, Pos, Size, Width, Closer int }
	var cases []struct {
		Input, After                     state
		Prior, Strip, Mode, FailAt, Code int
		Buffer                           []byte
		Writes                           [][]byte
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	injected := errors.New("injected flush write error")
	for i, tc := range cases {
		for op := range 3 {
			probe := flushProbe{mode: tc.Mode, failAt: tc.FailAt, injected: injected}
			w := Writer{output: &probe, minwidth: 2, padding: 1, tabwidth: 4, padbytes: [8]byte{' ', ' ', ' ', ' ', ' ', ' ', ' ', ' '},
				buf: tc.Buffer, pos: tc.Input.Pos, cell: cell{size: tc.Input.Size, width: tc.Input.Width},
				endChar: byte(tc.Input.Closer), lines: [][]cell{{}}}
			if tc.Prior != 0 {
				w.lines[0] = []cell{{size: 1, width: 1, htab: true}}
			}
			if tc.Strip != 0 {
				w.flags = StripEscape
			}
			var returned error
			panicValue := func() (value any) {
				defer func() { value = recover() }()
				switch op {
				case 0:
					w.flushNoDefers()
				case 1:
					returned = w.flush()
				case 2:
					returned = w.Flush()
				}
				return nil
			}()
			var wantErr error
			if tc.Code == 1 {
				wantErr = io.ErrShortWrite
			} else if tc.Code == 2 {
				wantErr = injected
			}
			valid := panicValue == nil && returned == wantErr
			if op == 0 && wantErr != nil {
				p, ok := panicValue.(osError)
				valid = ok && p.err == wantErr && returned == nil
			}
			wantState := tc.After
			if op != 0 {
				wantState = state{}
			}
			got := state{len(w.buf), w.pos, w.cell.size, w.cell.width, int(w.endChar)}
			reset := op != 0 || tc.Code == 0
			if !valid || got != wantState || !slices.EqualFunc(probe.calls, tc.Writes, bytes.Equal) ||
				(reset && (len(w.widths) != 0 || len(w.lines) != 1 || len(w.lines[0]) != 0)) {
				t.Fatalf("case %d operation %d: error=%v panic=%v state=%+v writes=%x; want error=%v state=%+v writes=%x",
					i, op, returned, panicValue, got, probe.calls, wantErr, wantState, tc.Writes)
			}
		}
	}
}
