package main

import (
	"fmt"
	"go/token"
	"log"
	"math"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	set := token.NewFileSet()
	file := set.AddFile("one.go", 31, 4)
	witnesses := []struct {
		pos  token.Pos
		want bool
	}{
		{token.NoPos, false},
		{-1, true},
		{math.MinInt, true},
		{math.MaxInt, true},
		{1, true},
		{30, true},
		{file.Pos(0), true},
		{file.Pos(4), true},
	}
	var input strings.Builder
	positiveOnly, registeredOnly := 0, 0
	for _, w := range witnesses {
		fmt.Fprintln(&input, int(w.pos))
		if got := w.pos.IsValid(); got != w.want {
			log.Fatalf("position %d: wanted %t, got %t", w.pos, w.want, got)
		}
		if (w.pos > 0) != w.want {
			positiveOnly++
		}
		if (set.File(w.pos) != nil) != w.want {
			registeredOnly++
		}
	}
	if positiveOnly != 2 || registeredOnly != 5 {
		log.Fatalf("mutation mismatches: positive only=%d, registered only=%d", positiveOnly, registeredOnly)
	}
	for i, row := range check.LeanRows("godiff-go-token-token-is-keyword", len(witnesses), strings.NewReader(input.String())) {
		fields := strings.Fields(row)
		if len(fields) != 6 || fields[5] != fmt.Sprint(witnesses[i].want) {
			log.Fatalf("position %d: Lean row %q, want Pos.IsValid %t", witnesses[i].pos, row, witnesses[i].want)
		}
	}
	fmt.Printf("Go and Lean passed %d Pos.IsValid controls.\n", len(witnesses))
}
