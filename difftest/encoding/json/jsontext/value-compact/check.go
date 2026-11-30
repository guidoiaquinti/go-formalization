package main

import (
	"bytes"
	"encoding/json"
	"encoding/json/jsontext"
	"fmt"
	"log"
	"math/rand"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func checkCompact(input, want string, fail bool, opts ...jsontext.Options) {
	value := jsontext.Value(input)
	err := value.Compact(opts...)
	if (err != nil) != fail || string(value) != want {
		log.Fatalf("Compact(%q): got %q, %v, want %q (error=%t)", input, value, err, want, fail)
	}
}

func main() {
	var input bytes.Buffer
	var want []string
	flags := []int{2, 3, 4, 5, 32, 33}
	makeOption := []func(bool) jsontext.Options{
		jsontext.AllowDuplicateNames, jsontext.AllowInvalidUTF8, jsontext.PreserveRawStrings,
	}
	var visit func([]int, []jsontext.Options, [3]bool)
	visit = func(codes []int, opts []jsontext.Options, state [3]bool) {
		// A zero flag is a no-op and keeps the empty sequence on its own row.
		fmt.Fprint(&input, "0")
		for _, code := range codes {
			fmt.Fprint(&input, " ", code)
		}
		fmt.Fprintln(&input)
		want = append(want, fmt.Sprintf("%t %t %t", state[0], state[1], state[2]))
		dup := " { \"x\" : 1, \"x\" : 2 } "
		invalid := " \"\xff\" "
		escaped := ` "\u0061" `
		dupOut := `{"x":1,"x":2}`
		if !state[0] {
			dupOut = dup
		}
		invalidOut := "\"\xff\""
		if !state[1] {
			invalidOut = invalid
		} else if !state[2] {
			invalidOut = "\"�\""
		}
		escapeOut := `"a"`
		if state[2] {
			escapeOut = `"\u0061"`
		}
		checkCompact(dup, dupOut, !state[0], opts...)
		checkCompact(invalid, invalidOut, !state[1], opts...)
		checkCompact(escaped, escapeOut, false, opts...)

		if len(codes) == 3 {
			return
		}
		for i, code := range flags {
			next := state
			next[i/2] = i%2 == 1
			visit(append(codes, code), append(opts, makeOption[i/2](next[i/2])), next)
		}
	}
	visit(nil, nil, [3]bool{true, true, true})
	for i, got := range check.LeanRows("godiff-jsontext-value-compact", len(want), &input) {
		if got != want[i] {
			log.Fatalf("option row %d: Lean %q, want %q", i, got, want[i])
		}
	}

	for _, malformed := range []string{"", " [1,] ", " true false ", " {\"x\": } ", " \"\\q\" "} {
		checkCompact(malformed, malformed, true)
	}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 20_000 {
			n := strconv.FormatInt(int64(rng.Uint64()), 10)
			value := " \t{ \"x\" : [ " + n + " , -0.0e+00, \"\\u0061 \\t\" ],\n \"x\" : true } \r\n"
			var compact bytes.Buffer
			if err := json.Compact(&compact, []byte(value)); err != nil {
				log.Fatalf("oracle failed for seed %d: %v", seed, err)
			}
			checkCompact(value, compact.String(), false)
		}
	}
}
