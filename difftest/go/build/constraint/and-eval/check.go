package main

import (
	"bytes"
	"fmt"
	"go/build/constraint"
	"log"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func invoke(expr constraint.Expr, predicate func(string) bool) (value bool, raised any) {
	defer func() { raised = recover() }()
	return expr.Eval(predicate), nil
}

func main() {
	var wire bytes.Buffer
	var expected []string
	x, y := &constraint.TagExpr{Tag: "left"}, &constraint.TagExpr{Tag: "right"}
	andExpr, orExpr := &constraint.AndExpr{X: x, Y: y}, &constraint.OrExpr{X: x, Y: y}
	panicValue := new(int)
	for left := range 3 {
		for right := range 3 {
			var calls []string
			predicate := func(tag string) bool {
				calls = append(calls, tag)
				mode := left
				if tag == "right" {
					mode = right
				}
				if mode == 2 {
					panic(panicValue)
				}
				return mode == 1
			}
			got, raised := invoke(andExpr, predicate)
			wantCalls, trace := "left right", "0 1"
			if left == 2 {
				wantCalls, trace = "left", "0"
			}
			if fmt.Sprint(calls) != "["+wantCalls+"]" {
				log.Fatalf("modes %d/%d: got calls %v, want %s", left, right, calls, wantCalls)
			}
			want := strconv.FormatBool(left == 1 && right == 1)
			if left == 2 || right == 2 {
				if raised != panicValue {
					log.Fatalf("modes %d/%d: panic identity changed: %v", left, right, raised)
				}
				want = "panic"
			} else if raised != nil || strconv.FormatBool(got) != want {
				log.Fatalf("modes %d/%d: got %t and panic %v, want %s", left, right, got, raised, want)
			}
			fmt.Fprintln(&wire, left, right)
			calls = nil
			orGot, orRaised := invoke(orExpr, predicate)
			orWant := strconv.FormatBool(left == 1 || right == 1)
			if raised == panicValue {
				orWant = "panic"
			}
			if fmt.Sprint(calls) != "["+wantCalls+"]" || orRaised != raised ||
				(orRaised == nil && strconv.FormatBool(orGot) != orWant) {
				log.Fatalf("disjunction modes %d/%d: got %t, panic %v, calls %v; want %s and calls %s", left, right, orGot, orRaised, calls, orWant, wantCalls)
			}
			expected = append(expected, want+" "+trace+"|"+orWant+" "+trace)
		}
	}
	for i, got := range check.LeanRows("godiff-constraint-and-eval", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("row %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean binary evaluation profiles matched per declaration\n", len(expected))
}
