package main

import (
	"bytes"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"runtime"
	"strconv"
	"text/scanner"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func outcome(pos *scanner.Position) (result string) {
	defer func() {
		if failure := recover(); failure != nil {
			if _, ok := failure.(runtime.Error); !ok {
				panic(failure)
			}
			result = "panic"
		}
	}()
	return strconv.FormatBool(pos.IsValid())
}

func main() {
	type testCase struct {
		pos  *scanner.Position
		want string
	}
	var cases []testCase
	var input bytes.Buffer
	add := func(pos scanner.Position) {
		fmt.Fprintf(&input, "1 %d\n", pos.Line)
		cases = append(cases, testCase{&pos, strconv.FormatBool(pos.Line >= 1)})
	}
	fmt.Fprintln(&input, "0 0")
	cases = append(cases, testCase{nil, "panic"})
	for _, line := range []int{math.MinInt, -1, 0, 1, math.MaxInt} {
		add(scanner.Position{Line: line})
		add(scanner.Position{Line: line, Column: math.MinInt, Offset: math.MaxInt, Filename: "file\x00.go"})
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			line := int(random.Uint64())
			if random.IntN(2) == 0 {
				line = random.IntN(3) - 1
			}
			add(scanner.Position{
				Line: line, Offset: int(random.Uint64()), Column: int(random.Uint64()),
				Filename: strconv.FormatUint(random.Uint64(), 16),
			})
		}
	}
	for i, lean := range check.LeanRows("godiff-scanner-position-is-valid", len(cases), &input) {
		tc := cases[i]
		goResult := outcome(tc.pos)
		if lean != tc.want || goResult != tc.want {
			log.Fatalf("case %d (%#v): Go %s, Lean %s, want %s", i, tc.pos, goResult, lean, tc.want)
		}
	}
	fmt.Printf("Go and Lean matched Position.IsValid on %d cases\n", len(cases))
}
