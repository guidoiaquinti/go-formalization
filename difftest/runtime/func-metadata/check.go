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

//go:noinline
func callPC() uintptr {
	pc, _, _, ok := runtime.Caller(1)
	if !ok {
		panic("missing fixture caller")
	}
	return pc
}

//go:noinline
func ordinary() (uintptr, uintptr) {
//line runtime_func_fixture.go:101
	first := callPC()
	second := callPC()
	return first, second
}

type receiver struct{}

//go:noinline
func (receiver) method() (uintptr, uintptr) {
//line runtime_func_fixture.go:201
	first := callPC()
	second := callPC()
	return first, second
}

//go:noinline
func closure() func() (uintptr, uintptr) {
	return func() (uintptr, uintptr) {
//line runtime_func_fixture.go:301
		first := callPC()
		second := callPC()
		return first, second
	}
}

func panics(f func()) (yes bool) {
	defer func() { yes = recover() != nil }()
	f()
	return
}

func main() {
	const source = "runtime_func_fixture.go"
	cases := []struct {
		fn    func() (uintptr, uintptr)
		name  string
		start int
	}{
		{ordinary, "main.ordinary", 101},
		{func() (uintptr, uintptr) { return receiver{}.method() }, "main.receiver.method", 201},
		{closure(), "main.closure.func1", 301},
	}

	var input strings.Builder
	var wants []string
	for i, fixture := range cases {
		first, second := fixture.fn()
		entry := reflect.ValueOf(fixture.fn).Pointer()
		if i == 1 {
			entry = reflect.ValueOf(receiver.method).Pointer()
		}
		desc := runtime.FuncForPC(first)
		if first == second || desc == nil || runtime.FuncForPC(second) != desc {
			log.Fatalf("%s: expected two distinct PCs in one descriptor", fixture.name)
		}
		want := fmt.Sprintf("%d\t%s\t%s:%d\t%s:%d",
			entry, fixture.name, source, fixture.start, source, fixture.start+1)
		file1, line1 := desc.FileLine(first)
		file2, line2 := desc.FileLine(second)
		got := fmt.Sprintf("%d\t%s\t%s:%d\t%s:%d",
			desc.Entry(), desc.Name(), filepath.Base(file1), line1, filepath.Base(file2), line2)
		if got != want {
			log.Fatalf("%s: Go = %q, want %q", fixture.name, got, want)
		}
		fmt.Fprintf(&input, "%d\t%s\t%d\t%s\t%d\t%d\t%s\t%d\n",
			entry, fixture.name, first, source, fixture.start, second, source, fixture.start+1)
		wants = append(wants, want)
	}

	var nilFunc *runtime.Func
	if nilFunc.Name() != "" || !panics(func() { nilFunc.Entry() }) ||
		!panics(func() { nilFunc.FileLine(0) }) {
		log.Fatal("unexpected nil *runtime.Func behavior")
	}
	input.WriteString("nil\n")
	wants = append(wants, "panic\t\tpanic")

	for i, got := range check.LeanRows("godiff-runtime-func-metadata", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			log.Fatalf("case %d: Lean = %q, want %q", i, got, wants[i])
		}
	}
	fmt.Println("Go and Lean agree on three non-inlined descriptors (six source PCs) and a nil receiver.")
}
