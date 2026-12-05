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

const source = "runtime_stack_fixture.go"

type result struct {
	pc   uintptr
	file string
	line int
	ok   bool
	n    int
}

//go:noinline
func leaf(mode bool, skip int, pcs []uintptr) result {
	if mode {
//line runtime_stack_fixture.go:101
		pc, file, line, ok := runtime.Caller(skip)
		return result{pc: pc, file: file, line: line, ok: ok}
	}
//line runtime_stack_fixture.go:201
	n := runtime.Callers(skip, pcs)
	return result{n: n}
}

//go:noinline
func middle(mode bool, skip int, pcs []uintptr) result {
//line runtime_stack_fixture.go:301
	return leaf(mode, skip, pcs)
}

//go:noinline
func outer(mode bool, skip int, pcs []uintptr) result {
//line runtime_stack_fixture.go:401
	return middle(mode, skip, pcs)
}

func position(name string, line int) string { return fmt.Sprintf("%s:%d", name, line) }

func main() {
	names := []string{"main.leaf", "main.middle", "main.outer"}
	lines := []int{101, 301, 401}
	entries := []uintptr{reflect.ValueOf(leaf).Pointer(), reflect.ValueOf(middle).Pointer(), reflect.ValueOf(outer).Pointer()}
	var input strings.Builder
	var wants []string
	var callPCs []uintptr

	for _, skip := range []int{0, 1, 2, 99} {
		r := outer(true, skip, nil)
		want := "none"
		if skip < len(names) {
			if !r.ok || r.pc == 0 || filepath.Base(r.file) != source || r.line != lines[skip] {
				log.Fatalf("Caller(%d): %+v", skip, r)
			}
			callPCs = append(callPCs, r.pc)
			want = position(names[skip], lines[skip])
		} else if r != (result{}) {
			log.Fatalf("Caller past the stack: %+v", r)
		}
		fmt.Fprintf(&input, "caller %d\n", skip)
		wants = append(wants, want)
	}

	stack := append([]string{"runtime.Callers"}, names...)
	stackLines := []int{0, 201, 301, 401}
	for _, skip := range []int{0, 1, 2, 3, 99} {
		maxSize := 4
		if skip < len(stack) {
			maxSize = len(stack) - skip
		}
		for size := 0; size <= maxSize; size++ {
			// A sentinel also checks that any tail beyond the returned count is untouched.
			pcs := []uintptr{1, 1, 1, 1, 1}
			r := outer(false, skip, pcs[:size])
			n := size
			if skip == 99 {
				n = 0
			}
			if r.n != n {
				log.Fatalf("Callers(%d, len=%d) = %d, want %d", skip, size, r.n, n)
			}
			for _, tail := range pcs[n:] {
				if tail != 1 {
					log.Fatal("Callers changed an unused slot")
				}
			}
			var want []string
			if n != 0 {
				frames := runtime.CallersFrames(pcs[:n])
				for j := range n {
					frame, more := frames.Next()
					index := skip + j
					if frame.PC == 0 || frame.Function != stack[index] || more != (j+1 < n) {
						log.Fatalf("Callers(%d, len=%d), frame %d: %+v", skip, size, j, frame)
					}
					if index != 0 && (frame.Line != stackLines[index] || filepath.Base(frame.File) != source) {
						log.Fatalf("Callers frame source: %+v", frame)
					}
					want = append(want, position(stack[index], stackLines[index]))
				}
			}
			fmt.Fprintf(&input, "callers %d %d\n", skip, size)
			wants = append(wants, strings.Join(want, ","))
		}
	}
	if got := outer(false, 0, nil).n; got != 0 {
		log.Fatalf("Callers into nil returned %d", got)
	}
	for i, pc := range append(callPCs, entries...) {
		index := i % len(names)
		desc := runtime.FuncForPC(pc)
		if desc == nil || desc.Name() != names[index] || desc.Entry() != entries[index] {
			log.Fatalf("FuncForPC(%#x) did not resolve to %s", pc, names[index])
		}
		table := callPCs
		if i >= len(names) {
			table = entries
		}
		fmt.Fprintf(&input, "lookup %d %d %d %d\n", pc, table[0], table[1], table[2])
		wants = append(wants, names[index])
	}
	for _, pc := range []uintptr{0, ^uintptr(0)} {
		if runtime.FuncForPC(pc) != nil {
			log.Fatalf("FuncForPC(%#x) resolved outside Go text", pc)
		}
		fmt.Fprintf(&input, "lookup %d %d %d %d\n", pc, entries[0], entries[1], entries[2])
		wants = append(wants, "none")
	}

	for i, row := range check.LeanRows("godiff-runtime-call-stack", len(wants), strings.NewReader(input.String())) {
		if row != wants[i] {
			log.Fatalf("row %d: Lean = %q, want %q", i, row, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d bounded call stack rows, plus the Go nil slice case.\n", len(wants))
}
