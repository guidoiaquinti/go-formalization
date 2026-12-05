package main

import (
	"bytes"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"strconv"
	"strings"
	"text/scanner"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func specification(pos scanner.Position) string {
	name := pos.Filename
	if name == "" {
		name = "<input>"
	}
	if pos.Line <= 0 {
		return name
	}
	return name + ":" + strconv.Itoa(pos.Line) + ":" + strconv.Itoa(pos.Column)
}

func encode(data string) string {
	parts := make([]string, len(data))
	for i := range len(data) {
		parts[i] = strconv.Itoa(int(data[i]))
	}
	return strings.Join(parts, ",")
}

func main() {
	var cases []scanner.Position
	var input bytes.Buffer
	add := func(pos scanner.Position) {
		fmt.Fprintf(&input, "%d %d", pos.Line, pos.Column)
		for i := range len(pos.Filename) {
			fmt.Fprintf(&input, " %d", pos.Filename[i])
		}
		input.WriteByte('\n')
		cases = append(cases, pos)
	}
	for _, name := range []string{"", "<input>", "f:1", "\x00\n\xff", "日本.go"} {
		for _, line := range []int{math.MinInt, -1, 0, 1, math.MaxInt} {
			for _, column := range []int{math.MinInt, -1, 0, 1, math.MaxInt} {
				add(scanner.Position{Filename: name, Line: line, Column: column, Offset: math.MaxInt})
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			name := make([]byte, random.IntN(21))
			for i := range name {
				name[i] = byte(random.Uint32())
			}
			add(scanner.Position{Filename: string(name), Line: int(random.Uint64()),
				Column: int(random.Uint64()), Offset: int(random.Uint64())})
		}
	}
	for i, lean := range check.LeanRows("godiff-scanner-position-string", len(cases), &input) {
		pos := cases[i]
		want := specification(pos)
		if got := pos.String(); got != want || lean != encode(want) {
			log.Fatalf("case %d (%#v): Go %q, Lean bytes %q, want %q", i, pos, got, lean, want)
		}
	}
	fmt.Printf("Go and Lean matched Position.String on %d cases\n", len(cases))
}
