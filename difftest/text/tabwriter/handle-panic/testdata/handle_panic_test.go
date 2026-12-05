package tabwriter

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"testing"
)

func TestGoLeanHandlePanic(t *testing.T) {
	wrapped := errors.New("wrapped error")
	previous := errors.New("previous error")
	check := func(op, kind int, value int64) {
		t.Helper()
		w := Writer{buf: make([]byte, 2, 4), pos: 1, cell: cell{size: 2, width: 1, htab: true},
			endChar: 255, lines: [][]cell{make([]cell, 1, 3)}, widths: make([]int, 2, 5)}
		buf, widths, first := &w.buf[0], &w.widths[0], &w.lines[0][0]
		operation := [...]string{"Flush", "Write", "Other"}[op]
		gotErr := previous
		repanic := func() (result any) {
			defer func() { result = recover() }()
			func() {
				defer w.handlePanic(&gotErr, operation)
				switch kind {
				case 1:
					var outputErr error
					if value != 0 {
						outputErr = wrapped
					}
					panic(osError{outputErr})
				case 2:
					panic(value)
				}
			}()
			return nil
		}()
		wantErr := error(previous)
		var wantPanic any
		switch kind {
		case 1:
			wantErr = nil
			if value != 0 {
				wantErr = wrapped
			}
		case 2:
			wantPanic = fmt.Sprintf("tabwriter: panic during %s (%d)", operation, value)
		}
		if gotErr != wantErr || repanic != wantPanic {
			t.Fatalf("operation %q kind %d value %d: err=%v panic=%v, want %v and %v",
				operation, kind, value, gotErr, repanic, wantErr, wantPanic)
		}
		if op == 0 && kind != 0 {
			if len(w.buf) != 0 || w.pos != 0 || w.cell != (cell{}) || w.endChar != 0 ||
				len(w.lines) != 1 || len(w.lines[0]) != 0 || len(w.widths) != 0 {
				t.Fatalf("operation %q kind %d: state was not reset: %+v", operation, kind, w)
			}
		} else if len(w.buf) != 2 || w.pos != 1 || w.cell != (cell{size: 2, width: 1, htab: true}) ||
			w.endChar != 255 || len(w.lines) != 1 || len(w.lines[0]) != 1 || len(w.widths) != 2 {
			t.Fatalf("operation %q kind %d: state changed: %+v", operation, kind, w)
		}
		if cap(w.buf) != 4 || cap(w.widths) != 5 || cap(w.lines[0]) != 3 ||
			&w.buf[:4][0] != buf || &w.widths[:5][0] != widths || &w.lines[0][:3][0] != first {
			t.Fatalf("operation %q kind %d: backing storage changed", operation, kind)
		}
	}
	for op := range 3 {
		check(op, 0, 0)
		check(op, 1, 0)
		check(op, 1, 1)
		check(op, 2, -1)
		check(op, 2, 0)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			op, kind, value := random.IntN(3), random.IntN(3), int64(random.Uint64())
			if kind == 1 {
				value &= 1
			}
			check(op, kind, value)
		}
	}
}
