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
	kinds, output string
	steps         []string
	space         bool
}

func main() {
	fixtures := []fixture{
		{"]t", "true\n", []string{"syntax@0", "ok@5"}, false},
		{"[t?f]", "[true,false]\n", []string{"ok@1", "ok@5", "syntax@5", "ok@11", "ok@13"}, false},
		{"[[]n]", "[[], null]\n", []string{"ok@1", "ok@2", "ok@3", "ok@9", "ok@11"}, true},
		{"[]]", "[]\n", []string{"ok@1", "ok@3", "syntax@3"}, false},
	}
	seeds := []int64{17, 29, 71, 103, 211}
	literals := []string{"null", "false", "true"}
	for _, seed := range seeds {
		rng := rand.New(rand.NewSource(seed))
		for range 10000 {
			space := rng.Intn(2) == 1
			separator := ","
			if space {
				separator = ", "
			}
			first, second := literals[rng.Intn(3)], literals[rng.Intn(3)]
			kinds := string(first[0]) + string(second[0])
			last := 1 + len(first)
			steps := []string{"ok@1", fmt.Sprintf("ok@%d", last)}
			if rng.Intn(3) == 0 {
				kinds = kinds[:1] + "?" + kinds[1:]
				steps = append(steps, fmt.Sprintf("syntax@%d", last))
			}
			last += len(separator) + len(second)
			steps = append(steps, fmt.Sprintf("ok@%d", last), fmt.Sprintf("ok@%d", last+2))
			fixtures = append(fixtures, fixture{"[" + kinds + "]", "[" + first + separator + second + "]\n", steps, space})
		}
	}
	tokens := map[byte]jsontext.Token{
		'[': jsontext.BeginArray, ']': jsontext.EndArray,
		'n': jsontext.Null, 'f': jsontext.False, 't': jsontext.True,
		'?': {},
	}
	var wire bytes.Buffer
	want := make([]string, 0, len(fixtures))
	for i, f := range fixtures {
		var out bytes.Buffer
		enc := jsontext.NewEncoder(&out, jsontext.SpaceAfterComma(f.space))
		for j, kind := range []byte(f.kinds) {
			err := enc.WriteToken(tokens[kind])
			status := "ok"
			if err != nil {
				var syntax *jsontext.SyntacticError
				if !errors.As(err, &syntax) {
					log.Fatalf("fixture %d step %d: %v", i, j, err)
				}
				status = "syntax"
			}
			if got := fmt.Sprintf("%s@%d", status, enc.OutputOffset()); got != f.steps[j] {
				log.Fatalf("fixture %d %q space=%t step %d: %s, want %s", i, f.kinds, f.space, j, got, f.steps[j])
			}
		}
		if out.String() != f.output {
			log.Fatalf("fixture %d %q space=%t: output %q, want %q", i, f.kinds, f.space, out.String(), f.output)
		}
		space := 0
		if f.space {
			space = 1
		}
		fmt.Fprint(&wire, space)
		for _, kind := range []byte(f.kinds) {
			fmt.Fprintf(&wire, " %d", byte(tokens[kind].Kind()))
		}
		fmt.Fprintln(&wire)
		var expected strings.Builder
		expected.WriteString(strings.Join(f.steps, " ") + " |")
		for _, b := range []byte(f.output) {
			fmt.Fprintf(&expected, " %d", b)
		}
		want = append(want, expected.String())
	}
	for i, got := range check.LeanRows("godiff-jsontext-encoder-write-token", len(fixtures), &wire) {
		if got != want[i] {
			log.Fatalf("fixture %d %q: Lean %q, want %q", i, fixtures[i].kinds, got, want[i])
		}
	}
	fmt.Printf("%d Encoder.WriteToken traces passed\n", len(fixtures))
}
