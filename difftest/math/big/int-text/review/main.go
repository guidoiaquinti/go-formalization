package main

import (
	"encoding/gob"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Value          string
	Base, Capacity int
	Nil            bool
	Prefix         []byte
	Want           string
}

func main() {
	const panicBase = "panic:invalid base"
	var cases []fixture
	add := func(value string, base, cap int, nilValue bool, prefix string, fields [8]string) {
		wire := make([]string, len(fields))
		for i, s := range fields {
			wire[i] = s
			if s != panicBase {
				wire[i] = hex.EncodeToString([]byte(s))
			}
		}
		cases = append(cases, fixture{value, base, cap, nilValue, []byte(prefix), strings.Join(wire, "|")})
	}
	prefix := "p\x00\xff"
	add("-2267", 62, 7, false, prefix, [8]string{"-Az", prefix + "-Az", "-2267", prefix + "-2267", "-2267", "-2267", "-Az", "Az"})
	add("36", 37, 0, false, prefix, [8]string{"A", prefix + "A", "36", prefix + "36", "36", "36", "A", "A"})
	add("0", 63, 5, false, prefix, [8]string{panicBase, panicBase, "0", prefix + "0", "0", "0", panicBase, panicBase})
	add("0", 1, 5, true, prefix, [8]string{"<nil>", prefix + "<nil>", "<nil>", prefix + "<nil>", "<nil>", "null", panicBase, panicBase})
	add("61", 62, 1, true, prefix, [8]string{"<nil>", prefix + "<nil>", "<nil>", prefix + "<nil>", "<nil>", "null", "Z", "Z"})
	f, err := os.CreateTemp("", "golean-review-int-text-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		nilFlag := 0
		if c.Nil {
			nilFlag = 1
		}
		fmt.Fprint(&input, c.Value, " ", nilFlag, " ", c.Base)
		for _, v := range c.Prefix {
			fmt.Fprint(&input, " ", v)
		}
		fmt.Fprintln(&input)
		must(enc.Encode(c))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_INT_TEXT", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanIntText", "difftest/math/big/int-text/testdata/text_test.go"))
	var mismatches [8]int
	for i, got := range check.LeanRows("godiff-math-big-int-text", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].Want {
			log.Fatalf("fixture %d: got %q, want %q", i, got, cases[i].Want)
		}
		fields := strings.Split(got, "|")
		mutants := [8]string{fields[2], fields[0], "", fields[2], "", fields[4], fields[7], fields[7]}
		if fields[7] != panicBase {
			decoded, err := hex.DecodeString(fields[7])
			must(err)
			mutants[7] = hex.EncodeToString([]byte(strings.ToLower(string(decoded))))
		}
		for j, field := range fields {
			if field != mutants[j] {
				mismatches[j]++
			}
		}
	}
	if want := [8]int{3, 4, 5, 5, 5, 2, 1, 3}; mismatches != want {
		log.Fatalf("mutation mismatches %v, want %v", mismatches, want)
	}
	fmt.Printf("%d independent pinned Go and Lean fixtures, mutation mismatches %v\n", len(cases), mismatches)
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
