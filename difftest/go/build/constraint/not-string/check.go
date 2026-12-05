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

func render(expr *constraint.NotExpr) (result string, raised any) {
	defer func() { raised = recover() }()
	return expr.String(), nil
}

func main() {
	var wire bytes.Buffer
	var expected []string
	record := func(tag string, mode int) {
		x, y := &constraint.TagExpr{Tag: tag}, &constraint.TagExpr{Tag: "other"}
		var child constraint.Expr = x
		text := tag
		switch mode {
		case 1:
			child, text = &constraint.NotExpr{X: x}, "!"+tag
		case 2:
			child, text = &constraint.AndExpr{X: x, Y: y}, tag+" && other"
		case 3:
			child, text = &constraint.OrExpr{X: x, Y: y}, tag+" || other"
		case 4:
			child = nil
		case 6:
			child = (*constraint.TagExpr)(nil)
		}
		expr := &constraint.NotExpr{X: child}
		if mode == 5 {
			expr = nil
		}
		got, raised := render(expr)
		fmt.Fprint(&wire, mode)
		for _, b := range []byte(text) {
			fmt.Fprint(&wire, " ", b)
		}
		fmt.Fprintln(&wire)
		if mode >= 4 {
			if _, ok := raised.(runtime.Error); !ok {
				log.Fatalf("mode %d: wanted runtime panic, got %v", mode, raised)
			}
			expected = append(expected, "panic")
			return
		}
		want := "!" + text
		if mode == 2 || mode == 3 {
			want = "!(" + text + ")"
		}
		if raised != nil || got != want {
			log.Fatalf("mode %d tag %q: got %q with panic %v, want %q", mode, tag, got, raised, want)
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
	for _, tag := range []string{"", "linux", "\x00\xff", "日本語", "a || b"} {
		for mode := range 7 {
			record(tag, mode)
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			tag := make([]byte, random.Intn(32))
			random.Read(tag)
			record(string(tag), i%4)
		}
	}
	for i, got := range check.LeanRows("godiff-constraint-not-string", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("row %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean negation rendering cases matched\n", len(expected))
}
