package main

import (
	"fmt"
	"log"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const source = "runtime_frames_fixture.go"

//go:noinline
func capture(pcs []uintptr) int {
	return runtime.Callers(1, pcs)
}

func inlineSite(pcs []uintptr) int {
//line runtime_frames_fixture.go:101
	return capture(pcs)
}

//go:noinline
func leaf(pcs []uintptr) int {
//line runtime_frames_fixture.go:201
	return inlineSite(pcs)
}

//go:noinline
func middle(pcs []uintptr) int {
//line runtime_frames_fixture.go:301
	return leaf(pcs)
}

//go:noinline
func outer(pcs []uintptr) int {
//line runtime_frames_fixture.go:401
	return middle(pcs)
}

type fixture struct {
	returnPC uintptr
	entry    uintptr
	name     string
	line     int
	inline   bool
}

func main() {
	var pcs [7]uintptr
	if n := outer(pcs[:]); n != len(pcs) {
		log.Fatalf("captured %d PCs, want %d", n, len(pcs))
	}
	leafEntry := reflect.ValueOf(leaf).Pointer()
	runtimeMain := runtime.FuncForPC(pcs[6] - 1)
	if runtimeMain == nil {
		log.Fatal("missing runtime.main descriptor")
	}
	fixtures := map[byte]fixture{
		'I': {pcs[1], leafEntry, "main.inlineSite", 101, true},
		'A': {pcs[2], leafEntry, "main.leaf", 201, false},
		'B': {pcs[3], reflect.ValueOf(middle).Pointer(), "main.middle", 301, false},
		'C': {pcs[4], reflect.ValueOf(outer).Pointer(), "main.outer", 401, false},
		'R': {pcs[6], runtimeMain.Entry(), "runtime.main", 302, false},
	}
	var input strings.Builder
	var wants []string
	run := func(row string) {
		var raw []uintptr
		var resolved []byte
		for i := range len(row) {
			label := row[i]
			if label == 'x' {
				raw = append(raw, 0)
			} else {
				raw = append(raw, fixtures[label].returnPC)
				resolved = append(resolved, label)
			}
		}
		before := append([]uintptr(nil), raw...)
		frames := runtime.CallersFrames(raw)
		var want []string
		for i := 0; i < len(row)+2; i++ {
			frame, more := frames.Next()
			if i >= len(resolved) {
				if frame != (runtime.Frame{}) || more {
					log.Fatalf("%q exhausted step %d: %+v, more %t", row, i, frame, more)
				}
				want = append(want, "-:false")
				continue
			}
			label := resolved[i]
			f := fixtures[label]
			wantFile := source
			if label == 'R' {
				wantFile = "proc.go"
			}
			if frame.Entry != f.entry || frame.PC != f.returnPC-1 || frame.Function != f.name ||
				filepath.Base(frame.File) != wantFile || frame.Line != f.line ||
				(frame.Func == nil) != f.inline || more != (i+1 < len(resolved)) {
				log.Fatalf("%q step %d: %+v, more %t, expected %+v", row, i, frame, more, f)
			}
			if frame.Func != nil && (frame.Func.Entry() != f.entry || frame.Func.Name() != f.name) {
				log.Fatalf("%q step %d: wrong physical descriptor", row, i)
			}
			want = append(want, fmt.Sprintf("%c:%t", label, i+1 < len(resolved)))
		}
		for i, pc := range raw {
			if pc != before[i] {
				log.Fatalf("%q: input slice changed at %d", row, i)
			}
		}
		fmt.Fprintln(&input, row)
		wants = append(wants, strings.Join(want, ","))
	}

	var enumerate func(string)
	enumerate = func(prefix string) {
		run(prefix)
		if len(prefix) < 4 {
			for _, label := range []byte{'x', 'A', 'B', 'C'} {
				enumerate(prefix + string(label))
			}
		}
	}
	enumerate("")
	for _, row := range []string{"I", "IA", "IAB", "IABC", "R", "RxAR", "IABCR"} {
		run(row)
	}

	for i, row := range check.LeanRows("godiff-runtime-callers-frames", len(wants), strings.NewReader(input.String())) {
		if row != wants[i] {
			log.Fatalf("row %d: Lean = %q, want %q", i, row, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d deterministic PC lists and all Next steps.\n", len(wants))
}
