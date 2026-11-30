package main

import (
	"bytes"
	"encoding/json/jsontext"
	"fmt"
	"log"
	"math/rand"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func canonicalize(input, want string, fail bool, opts ...jsontext.Options) {
	value := jsontext.Value(input)
	err := value.Canonicalize(opts...)
	if (err != nil) != fail || string(value) != want {
		log.Fatalf("Canonicalize(%q): got %q, %v, want %q (error=%t)", input, value, err, want, fail)
	}
}

func main() {
	var input bytes.Buffer
	var expected []string
	codes := []int{64, 65, 128, 129, 256, 257}
	options := []func(bool) jsontext.Options{
		jsontext.CanonicalizeRawInts, jsontext.CanonicalizeRawFloats, jsontext.ReorderRawObjects,
	}
	var visit func([]int, []jsontext.Options, [3]bool)
	visit = func(flags []int, opts []jsontext.Options, state [3]bool) {
		fmt.Fprint(&input, "0")
		for _, flag := range flags {
			fmt.Fprint(&input, " ", flag)
		}
		fmt.Fprintln(&input)
		expected = append(expected, fmt.Sprintf("%t %t %t", state[0], state[1], state[2]))

		integer, float, object := "9007199254740993", "1.00e0", `{"z":0,"a":1}`
		if state[0] {
			integer = "9007199254740992"
		}
		if state[1] {
			float = "1"
		}
		if state[2] {
			object = `{"a":1,"z":0}`
		}
		canonicalize(" 9007199254740993 ", integer, false, opts...)
		canonicalize(" 1.00e0 ", float, false, opts...)
		canonicalize(` { "z":0, "a":1 } `, object, false, opts...)
		if len(flags) < 3 {
			for i, code := range codes {
				next := state
				next[i/2] = i%2 == 1
				visit(append(flags, code), append(opts, options[i/2](next[i/2])), next)
			}
		}
	}
	visit(nil, nil, [3]bool{true, true, true})
	for i, got := range check.LeanRows("godiff-jsontext-value-canonicalize", len(expected), &input) {
		if got != expected[i] {
			log.Fatalf("option row %d: Lean %q, want %q", i, got, expected[i])
		}
	}

	for _, malformed := range []string{"", " [1,] ", " true false ", ` {"a":1,"\u0061":2} `, "\"\xff\""} {
		canonicalize(malformed, malformed, true)
	}
	canonicalize(` {"":0,"😀":1,"a":"\u0061"} `, `{"a":"a","😀":1,"":0}`, false)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 20_000 {
			n := strconv.Itoa(rng.Intn(10_000_000))
			value := " { \"z\" : " + n + ".000 , \"a\" : [ -0.0, \"\\u0061\", " + n + " ] } "
			want := `{"a":[0,"a",` + n + `],"z":` + n + "}"
			canonicalize(value, want, false)
			canonicalize(want, want, false)
		}
	}
}
