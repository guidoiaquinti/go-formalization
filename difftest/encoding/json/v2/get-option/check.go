package main

import (
	"bytes"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var wire bytes.Buffer
	var want []string
	for index, tc := range []struct {
		options                         json.Options
		deterministic, hasDeterministic bool
		indent                          string
		hasIndent                       bool
	}{
		{nil, false, false, "", false},
		{json.Deterministic(false), false, true, "", false},
		{json.Deterministic(true), true, true, "", false},
		{jsontext.WithIndent("\t"), false, false, "\t", true},
		{jsontext.WithIndent(""), false, false, "", true},
		{json.JoinOptions(jsontext.WithIndent(" "), json.Deterministic(true)), true, true, " ", true},
	} {
		calls := 0
		gotDet, hasDet := json.GetOption(tc.options, func(zero bool) json.Options {
			calls++
			if zero {
				log.Fatal("GetOption supplied nonzero bool")
			}
			return json.Deterministic(zero)
		})
		if calls != 1 || gotDet != tc.deterministic || hasDet != tc.hasDeterministic {
			log.Fatalf("fixture %d: deterministic %t/%t, %d calls", index, gotDet, hasDet, calls)
		}
		fmt.Fprintln(&wire, index, 0)
		want = append(want, fmt.Sprintf("true %t %t", tc.deterministic, tc.hasDeterministic))
		calls = 0
		gotIndent, hasIndent := json.GetOption(tc.options, func(zero string) json.Options {
			calls++
			if zero != "" {
				log.Fatal("GetOption supplied nonzero string")
			}
			return jsontext.WithIndent(zero)
		})
		if calls != 1 || gotIndent != tc.indent || hasIndent != tc.hasIndent {
			log.Fatalf("fixture %d: indent %q/%t, %d calls", index, gotIndent, hasIndent, calls)
		}
		var b byte
		if tc.indent != "" {
			b = tc.indent[0]
		}
		fmt.Fprintln(&wire, index, 1)
		want = append(want, fmt.Sprintf("true %d %t", b, tc.hasIndent))
		calls = 0
		panicValue := func() (caught any) {
			defer func() { caught = recover() }()
			json.GetOption(tc.options, func(zero int) json.Options {
				calls++
				if zero != 0 {
					log.Fatal("GetOption supplied nonzero int")
				}
				panic("setter panic")
			})
			return nil
		}()
		if calls != 1 || panicValue != "setter panic" {
			log.Fatalf("fixture %d: panic %v, %d calls", index, panicValue, calls)
		}
		fmt.Fprintln(&wire, index, 2)
		want = append(want, "true setter panic")
	}
	for i, got := range check.LeanRows("godiff-json-v2-get-option", len(want), &wire) {
		if got != want[i] {
			log.Fatalf("fixture %d: Lean %q, want %q", i, got, want[i])
		}
	}
	fmt.Printf("%d GetOption cases passed\n", len(want))
}
