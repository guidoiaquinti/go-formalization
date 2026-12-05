package main

import (
	"bytes"
	"fmt"
	"go/build/constraint"
	"log"
	"math/rand"
	"runtime"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func operand(tag string, mode int) (constraint.Expr, string) {
	x, y := &constraint.TagExpr{Tag: tag}, &constraint.TagExpr{Tag: "other"}
	switch mode {
	case 0:
		return x, tag
	case 1:
		return &constraint.NotExpr{X: x}, "!" + tag
	case 2:
		return &constraint.AndExpr{X: x, Y: y}, tag + " && other"
	case 3:
		return &constraint.OrExpr{X: x, Y: y}, tag + " || other"
	case 4:
		return nil, ""
	default:
		return (*constraint.TagExpr)(nil), ""
	}
}

func render(expr constraint.Expr) (result string, raised any) {
	defer func() { raised = recover() }()
	return expr.String(), nil
}

func main() {
	var wire bytes.Buffer
	var expected []string
	record := func(tag string, l, r int) {
		x, left := operand(tag, l)
		y, right := operand("right"+tag, r)
		recordRendering := func(expr constraint.Expr, wrap int, separator string) {
			left, right := left, right
			got, raised := render(expr)
			fmt.Fprint(&wire, wrap, " ", l, " ", r, " ", len(left))
			for _, b := range []byte(left + right) {
				fmt.Fprint(&wire, " ", b)
			}
			fmt.Fprintln(&wire)
			if l >= 4 || r >= 4 {
				if _, ok := raised.(runtime.Error); !ok {
					log.Fatalf("%T operands %d/%d: expected runtime panic, got %v", expr, l, r, raised)
				}
				expected = append(expected, "panic")
				return
			}
			if l == wrap {
				left = "(" + left + ")"
			}
			if r == wrap {
				right = "(" + right + ")"
			}
			want := left + separator + right
			if raised != nil || got != want {
				log.Fatalf("%T operands %d/%d: got %q with panic %v, want %q", expr, l, r, got, raised, want)
			}
			var encoded strings.Builder
			for i, b := range []byte(want) {
				if i != 0 {
					encoded.WriteByte(' ')
				}
				fmt.Fprint(&encoded, b)
			}
			expected = append(expected, encoded.String())
		}
		recordRendering(&constraint.AndExpr{X: x, Y: y}, 3, " && ")
		recordRendering(&constraint.OrExpr{X: x, Y: y}, 2, " || ")
	}
	for _, tag := range []string{"", "linux", "\x00\xff", "日本語", "a || b"} {
		for l := range 6 {
			for r := range 6 {
				record(tag, l, r)
			}
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			tag := make([]byte, random.Intn(32))
			random.Read(tag)
			record(string(tag), i%4, i/4%4)
		}
	}
	for i, got := range check.LeanRows("godiff-constraint-and-string", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("row %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean rendering cases matched per operator\n", len(expected)/2)
}
