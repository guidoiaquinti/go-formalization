package main

import (
	"fmt"
	"go/token"
	"log"
	"math"
	"math/rand/v2"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func nilPosition() (raised any) {
	defer func() { raised = recover() }()
	var pos *token.Position
	pos.IsValid()
	return nil
}

func formatted(name string, line, column int) string {
	if line <= 0 {
		if name == "" {
			return "-"
		}
		return name
	}
	var pieces []string
	if name != "" {
		pieces = append(pieces, name)
	}
	pieces = append(pieces, strconv.Itoa(line))
	if column != 0 {
		pieces = append(pieces, strconv.Itoa(column))
	}
	return strings.Join(pieces, ":")
}

func main() {
	if raised := nilPosition(); raised == nil {
		log.Fatal("nil position unexpectedly returned")
	} else if _, ok := raised.(runtime.Error); !ok {
		log.Fatalf("nil position panic was %T, want runtime.Error", raised)
	}

	var input strings.Builder
	input.WriteString("0 0 0 0 0\n")
	expected := []string{"panic | -"}
	appendCase := func(filename, offset, line, column int) {
		name := ""
		if filename != 0 {
			name = "C:/fixture.go"
		}
		pos := token.Position{Filename: name, Offset: offset, Line: line, Column: column}
		want := line > 0
		if got := pos.IsValid(); got != want {
			log.Fatalf("position %+v: Go returned %t, want %t", pos, got, want)
		}
		fmt.Fprintf(&input, "1 %d %d %d %d\n", filename, offset, line, column)
		wantString := formatted(name, line, column)
		if got := pos.String(); got != wantString {
			log.Fatalf("position %+v: Go String returned %q, want %q", pos, got, wantString)
		}
		expected = append(expected, fmt.Sprintf("%t | %s", want, wantString))
	}

	edges := []int{math.MinInt, -1, 0, 1, math.MaxInt}
	for filename := range 2 {
		for _, line := range edges {
			for _, offset := range edges {
				for _, column := range edges {
					appendCase(filename, offset, line, column)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			appendCase(random.IntN(2), int(random.Uint64()), int(random.Uint64()), int(random.Uint64()))
		}
	}
	for i, got := range check.LeanRows("godiff-go-token-position-is-valid", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d position profiles agreed for IsValid and String in Go and Lean\n", len(expected))
}
