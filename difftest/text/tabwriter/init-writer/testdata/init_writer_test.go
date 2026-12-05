package tabwriter

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"reflect"
	"testing"
)

func TestGoLeanInitWriter(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_TABWRITER_INIT_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Output                      int
		MinWidth, TabWidth, Padding int
		Pad                         byte
		Flags                       uint
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	const negative = "negative minwidth, tabwidth, or padding"
	outputs := [...]io.Writer{nil, new(bytes.Buffer), new(bytes.Buffer)}
	for i, tc := range cases {
		out := outputs[tc.Output]
		makeOld := func() Writer {
			return Writer{output: outputs[1], minwidth: 99, tabwidth: 98, padding: 97,
				buf: make([]byte, 2, 4), pos: 1, cell: cell{size: 2, width: 1, htab: true}, endChar: 255,
				lines: [][]cell{make([]cell, 1, 3)}, widths: make([]int, 2, 5)}
		}
		old := makeOld()
		buf, widths, first := &old.buf[0], &old.widths[0], &old.lines[0][0]
		var initialized, fresh, second *Writer
		call := func(f func()) (panicValue any) {
			defer func() { panicValue = recover() }()
			f()
			return nil
		}
		initPanic := call(func() { initialized = old.Init(out, tc.MinWidth, tc.TabWidth, tc.Padding, tc.Pad, tc.Flags) })
		newPanic := call(func() { fresh = NewWriter(out, tc.MinWidth, tc.TabWidth, tc.Padding, tc.Pad, tc.Flags) })
		if min(tc.MinWidth, tc.TabWidth, tc.Padding) < 0 {
			if initPanic != negative || newPanic != negative || initialized != nil || fresh != nil ||
				!reflect.DeepEqual(old, makeOld()) || &old.buf[0] != buf || &old.widths[0] != widths || &old.lines[0][0] != first {
				t.Fatalf("case %d: negative configuration did not panic before mutation", i)
			}
			continue
		}
		if initPanic != nil || newPanic != nil || initialized != &old || fresh == nil {
			t.Fatalf("case %d: unexpected results or panic: %v, %v", i, initPanic, newPanic)
		}
		second = NewWriter(out, tc.MinWidth, tc.TabWidth, tc.Padding, tc.Pad, tc.Flags)
		if fresh == second || fresh == &old {
			t.Fatalf("case %d: NewWriter did not allocate a distinct receiver", i)
		}
		wantFlags := tc.Flags
		if tc.Pad == '\t' {
			wantFlags &^= AlignRight
		}
		for _, w := range []*Writer{initialized, fresh} {
			if w.output != out || w.minwidth != tc.MinWidth || w.tabwidth != tc.TabWidth ||
				w.padding != tc.Padding || w.flags != wantFlags ||
				w.padbytes != [8]byte{tc.Pad, tc.Pad, tc.Pad, tc.Pad, tc.Pad, tc.Pad, tc.Pad, tc.Pad} ||
				len(w.buf) != 0 || w.pos != 0 || w.cell != (cell{}) || w.endChar != 0 ||
				len(w.lines) != 1 || len(w.lines[0]) != 0 || len(w.widths) != 0 {
				t.Fatalf("case %d: unexpected writer state %+v", i, w)
			}
		}
		if cap(old.buf) != 4 || cap(old.widths) != 5 || cap(old.lines[0]) != 3 ||
			&old.buf[:4][0] != buf || &old.widths[:5][0] != widths || &old.lines[0][:3][0] != first ||
			fresh.buf != nil || fresh.widths != nil || fresh.lines[0] != nil {
			t.Fatalf("case %d: unexpected retained backing storage", i)
		}
	}
}
