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

func checkIndent(input, want string, fail bool, opts ...jsontext.Options) {
	value := jsontext.Value(input)
	err := value.Indent(opts...)
	if (err != nil) != fail || string(value) != want {
		log.Fatalf("Indent(%q): got %q, %v, want %q (error=%t)", input, value, err, want, fail)
	}
}

func main() {
	var input bytes.Buffer
	var want []string
	flags := []int{2, 3, 4, 5, 32, 33, 2048, 2049}
	makeOption := []func(bool) jsontext.Options{
		jsontext.AllowDuplicateNames, jsontext.AllowInvalidUTF8, jsontext.PreserveRawStrings, jsontext.Multiline,
	}
	var visit func([]int, []jsontext.Options, [4]bool)
	visit = func(codes []int, opts []jsontext.Options, state [4]bool) {
		// A zero flag is a no-op and keeps the empty sequence on its own row.
		fmt.Fprint(&input, "0")
		for _, code := range codes {
			fmt.Fprint(&input, " ", code)
		}
		fmt.Fprintln(&input)
		want = append(want, fmt.Sprintf("%t %t %t %t", state[0], state[1], state[2], state[3]))
		dup := " { \"x\" : 1, \"x\" : 2 } "
		invalid := " \"\xff\" "
		escaped := ` "\u0061" `
		dupOut := `{"x": 1,"x": 2}`
		if state[3] {
			dupOut = "{\n\t\"x\": 1,\n\t\"x\": 2\n}"
		}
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
		checkIndent(dup, dupOut, !state[0], opts...)
		checkIndent(invalid, invalidOut, !state[1], opts...)
		checkIndent(escaped, escapeOut, false, opts...)

		if len(codes) == 3 {
			return
		}
		for i, code := range flags {
			next := state
			next[i/2] = i%2 == 1
			visit(append(codes, code), append(opts, makeOption[i/2](next[i/2])), next)
		}
	}
	visit(nil, nil, [4]bool{true, true, true, true})
	for i, got := range check.LeanRows("godiff-jsontext-value-indent", len(want), &input) {
		if got != want[i] {
			log.Fatalf("option row %d: Lean %q, want %q", i, got, want[i])
		}
	}

	checkIndent(` {"x":[1,2]} `, "{\n  \"x\":[\n    1,\n    2\n  ]\n}", false,
		jsontext.WithIndent("  "), jsontext.SpaceAfterColon(false))
	for _, malformed := range []string{"", " [1,] ", " true false ", " {\"x\": } ", " \"\\q\" "} {
		checkIndent(malformed, malformed, true)
	}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 20_000 {
			n := strconv.FormatInt(int64(rng.Uint64()), 10)
			value := " \t{ \"x\" : [ " + n + " , -0.0e+00, \"\\u0061 \\t\" ],\n \"x\" : true } \r\n"
			var indented bytes.Buffer
			if err := json.Indent(&indented, bytes.TrimSpace([]byte(value)), "", "\t"); err != nil {
				log.Fatalf("oracle failed for seed %d: %v", seed, err)
			}
			checkIndent(value, indented.String(), false)
		}
	}
}
