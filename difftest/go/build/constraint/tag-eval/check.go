package main

import (
	"bytes"
	"fmt"
	"go/build/constraint"
	"log"
	"math/rand"
	"runtime"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func invoke(expr constraint.Expr, callback func(string) bool) (value bool, raised any) {
	defer func() { raised = recover() }()
	return expr.Eval(callback), nil
}

func renderTag(expr *constraint.TagExpr) (tag string, raised any) {
	defer func() { raised = recover() }()
	return expr.String(), nil
}

func main() {
	var wire bytes.Buffer
	var expected []string
	marker := new(int)
	record := func(tag string, receiver, mode int) {
		var expr *constraint.TagExpr
		if receiver == 1 {
			expr = &constraint.TagExpr{Tag: tag}
		}
		calls := 0
		var callback func(string) bool
		if mode != 3 {
			callback = func(got string) bool {
				calls++
				if got != tag {
					log.Fatalf("callback received %q, want %q", got, tag)
				}
				if mode == 2 {
					panic(marker)
				}
				return mode == 1
			}
		}
		got, raised := invoke(expr, callback)
		switch {
		case receiver == 0 || mode == 3:
			if _, ok := raised.(runtime.Error); !ok || calls != 0 {
				log.Fatalf("expected runtime panic without callback, got %v and %d calls", raised, calls)
			}
			expected = append(expected, "panic panic")
		case mode == 2:
			if raised != marker || calls != 1 {
				log.Fatalf("callback panic or call count changed: %v, %d", raised, calls)
			}
			expected = append(expected, "panic panic")
		default:
			want := mode == 1
			if got != want || raised != nil || calls != 1 {
				log.Fatalf("callback result or call count changed: %t, %v, %d", got, raised, calls)
			}
			expected = append(expected, strconv.FormatBool(want)+" "+strconv.FormatBool(!want))
		}
		tagCalls := calls
		calls = 0
		var negation *constraint.NotExpr
		if receiver == 1 {
			negation = &constraint.NotExpr{X: expr}
		}
		negated, negationPanic := invoke(negation, callback)
		if calls != tagCalls || (raised == nil && (negationPanic != nil || negated == got)) ||
			(raised == marker && negationPanic != marker) {
			log.Fatalf("negation changed callback behavior: result %t, panic %v, calls %d", negated, negationPanic, calls)
		}
		if _, ok := raised.(runtime.Error); ok {
			if _, ok := negationPanic.(runtime.Error); !ok {
				log.Fatalf("negation did not propagate the runtime panic: %v", negationPanic)
			}
		}
		actualTag, stringPanic := renderTag(expr)
		var rendered bytes.Buffer
		if receiver == 0 {
			if _, ok := stringPanic.(runtime.Error); !ok {
				log.Fatalf("nil tag receiver: expected runtime panic, got %v", stringPanic)
			}
			rendered.WriteString("panic")
		} else {
			if actualTag != tag || stringPanic != nil {
				log.Fatalf("String returned %q and panic %v, want %q", actualTag, stringPanic, tag)
			}
			rendered.WriteString("tag")
			for _, b := range []byte(tag) {
				fmt.Fprint(&rendered, " ", b)
			}
		}
		expected[len(expected)-1] += " " + rendered.String()
		fmt.Fprint(&wire, receiver, " ", mode)
		for _, b := range []byte(tag) {
			fmt.Fprint(&wire, " ", b)
		}
		fmt.Fprintln(&wire)
	}
	for _, tag := range []string{"", "linux", "日本語", "\x00\xff", "a && b"} {
		for receiver := range 2 {
			for mode := range 4 {
				record(tag, receiver, mode)
			}
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			tag := make([]byte, random.Intn(32))
			random.Read(tag)
			record(string(tag), i%2, i/2%4)
		}
	}
	for i, got := range check.LeanRows("godiff-constraint-tag-eval", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("row %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean tag evaluation, negation and rendering cases matched per declaration\n", len(expected))
}
