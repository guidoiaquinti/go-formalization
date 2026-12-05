package main

import (
	"fmt"
	"log"
	"reflect"
	"runtime"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type First int
type Second int
type Outputs func(First, ...bool) (Second, First)

func actual(t reflect.Type, i int) (out reflect.Type, raised any) {
	defer func() { raised = recover() }()
	return t.Out(i), nil
}

func main() {
	signature := reflect.TypeFor[Outputs]()
	notFunc := reflect.TypeFor[*Outputs]()
	witnesses := []struct {
		typ        reflect.Type
		index      int
		descriptor reflect.Type
		bounds     bool
		wire       string
		want       string
	}{
		{signature, 0, reflect.TypeFor[Second](), false, "1 0 31 7", "31"},
		{signature, 1, reflect.TypeFor[First](), false, "1 1 31 7", "7"},
		{signature, -1, nil, true, "1 -1 31 7", "!runtime error: index out of range [-1]"},
		{signature, 2, nil, true, "1 2 31 7", "!runtime error: index out of range [2] with length 2"},
		{reflect.TypeFor[func(First)](), 0, nil, true, "1 0", "!runtime error: index out of range [0] with length 0"},
		{notFunc, -1, nil, false, "0 -1 42 109 97 105 110 46 79 117 116 112 117 116 115", "!reflect: Out of non-func type *main.Outputs"},
		{notFunc, 2, nil, false, "0 2 42 109 97 105 110 46 79 117 116 112 117 116 115", "!reflect: Out of non-func type *main.Outputs"},
	}
	var input strings.Builder
	for _, w := range witnesses {
		got, raised := actual(w.typ, w.index)
		if w.descriptor != nil {
			if got != w.descriptor || raised != nil {
				log.Fatalf("Go Out(%v, %d) = %v, panic %v, want exact type %v", w.typ, w.index, got, raised, w.descriptor)
			}
		} else {
			_, runtimePanic := raised.(runtime.Error)
			_, stringPanic := raised.(string)
			if got != nil || runtimePanic != w.bounds || stringPanic == w.bounds || "!"+fmt.Sprint(raised) != w.want {
				log.Fatalf("Go Out(%v, %d) = %v, panic %T %v, want %q", w.typ, w.index, got, raised, raised, w.want)
			}
		}
		fmt.Fprintln(&input, w.wire)
	}
	for i, got := range check.LeanRows("godiff-reflect-type-out", len(witnesses), strings.NewReader(input.String())) {
		if w := witnesses[i]; got != w.want {
			log.Fatalf("Lean Out(%v, %d) = %q, want %q", w.typ, w.index, got, w.want)
		}
	}
	fmt.Printf("Go and Lean passed %d output identity and panic controls.\n", len(witnesses))
}
