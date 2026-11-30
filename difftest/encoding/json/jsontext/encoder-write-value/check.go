package main

import (
	"bytes"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	input, output string
	space         bool
}

func main() {
	fixtures := []fixture{
		{" \r\ntrue\t", "true\n", false},
		{" [ ] ", "[]\n", true},
		{" [true, false ] ", "[true,false]\n", false},
		{" [true, false ] ", "[true, false]\n", true},
		{"true null", "", false},
		{"[true,]", "", false},
		{"[false null]", "", true},
		{"\t", "", false},
	}
	seeds := []int64{17, 29, 71, 103, 211}
	literals := []string{"null", "false", "true"}
	spaces := []string{"", " ", "\t", "\r\n"}
	for _, seed := range seeds {
		rng := rand.New(rand.NewSource(seed))
		for range 10000 {
			space := rng.Intn(2) == 1
			first, second := literals[rng.Intn(3)], literals[rng.Intn(3)]
			raw := spaces[rng.Intn(4)] + "[" + first + "," + spaces[rng.Intn(4)] + second + "]" + spaces[rng.Intn(4)]
			separator := ","
			if space {
				separator = ", "
			}
			output := "[" + first + separator + second + "]\n"
			if rng.Intn(4) == 0 {
				raw += " false"
				output = ""
			}
			fixtures = append(fixtures, fixture{raw, output, space})
		}
	}
	var wire bytes.Buffer
	want := make([]string, 0, len(fixtures))
	for i, f := range fixtures {
		var out bytes.Buffer
		enc := jsontext.NewEncoder(&out, jsontext.SpaceAfterComma(f.space))
		if err := enc.WriteValue(jsontext.Value("null")); err != nil {
			log.Fatalf("setup: %v", err)
		}
		err := enc.WriteValue(jsontext.Value(f.input))
		status := "ok"
		correct := err == nil
		if f.output == "" {
			status = "syntax"
			var syntax *jsontext.SyntacticError
			correct = errors.As(err, &syntax)
		}
		expected := "null\n" + f.output
		if !correct || out.String() != expected || enc.OutputOffset() != int64(len(expected)) {
			log.Fatalf("fixture %d input %q space=%t: got %q, %v, offset %d; want %q, %s",
				i, f.input, f.space, out.String(), err, enc.OutputOffset(), expected, status)
		}
		space := 0
		if f.space {
			space = 1
		}
		fmt.Fprint(&wire, space)
		for _, b := range []byte(f.input) {
			fmt.Fprintf(&wire, " %d", b)
		}
		fmt.Fprintln(&wire)
		var line strings.Builder
		fmt.Fprintf(&line, "%s %d", status, len(expected))
		for _, b := range []byte(expected) {
			fmt.Fprintf(&line, " %d", b)
		}
		want = append(want, line.String())
	}
	for i, got := range check.LeanRows("godiff-jsontext-encoder-write-value", len(fixtures), &wire) {
		if got != want[i] {
			log.Fatalf("fixture %d input %q: Lean %q, want %q", i, fixtures[i].input, got, want[i])
		}
	}
	fmt.Printf("%d Encoder.WriteValue cases passed\n", len(fixtures))
}
