package main

import (
	"fmt"
	"log"
	"reflect"
	"strings"
	"time"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type TestBox[T any] struct{ Value T }

type right struct {
	X int `tag:"]"`
}

func main() {
	witnesses := []struct {
		typ   reflect.Type
		named bool
		want  string
	}{
		{reflect.TypeFor[time.Duration](), true, "Duration"},
		{reflect.TypeFor[TestBox[map[string][]time.Duration]](), true, "TestBox[map[string][]time.Duration]"},
		{reflect.TypeFor[TestBox[struct {
			X int `tag:"["`
		}]](), true, "main.TestBox[struct { X int \"tag:\\\"[\\\"\" }]"},
		{reflect.TypeFor[TestBox[struct {
			X int `tag:"]"`
		}]](), true, "main.TestBox[struct { X int \"tag:\\\"]\\\"\" }]"},
		{reflect.TypeFor[TestBox[struct {
			X int `tag:"[example.org]"`
		}]](), true, "TestBox[struct { X int \"tag:\\\"[example.org]\\\"\" }]"},
		{reflect.TypeFor[*TestBox[right]](), false, ""},
	}
	var input strings.Builder
	for _, w := range witnesses {
		if got := w.typ.Name(); got != w.want {
			log.Fatalf("Go Name(%q) = %q, want %q", w.typ.String(), got, w.want)
		}
		if w.named {
			input.WriteByte('1')
		} else {
			input.WriteByte('0')
		}
		for _, point := range w.typ.String() {
			fmt.Fprintf(&input, " %d", point)
		}
		input.WriteByte('\n')
	}
	for i, got := range check.LeanRows("godiff-reflect-type-name", len(witnesses), strings.NewReader(input.String())) {
		w := witnesses[i]
		if got != "|"+w.want {
			log.Fatalf("Lean Name(%q) = %q, want %q", w.typ.String(), got, "|"+w.want)
		}
	}
	fmt.Printf("Go and Lean passed %d name and bracket controls.\n", len(witnesses))
}
