package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct{ N, Want string }

func main() {
	fixtures := []fixture{
		{"0", "false"}, {"1", "false"}, {"2", "true"}, {"4", "false"},
		{"3", "true"}, {"5", "true"}, {"9", "false"}, {"13", "true"},
		{"27", "false"}, {"63", "false"}, {"989", "true"}, {"1849", "false"},
		{"10469", "false"}, {"27971", "true"}, {"4611686014132420609", "false"},
		{"170141183460469231731687303715884105727", "true"},
	}
	f, err := os.CreateTemp("", "go-lean-lucas-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range fixtures {
		fmt.Fprintln(&input, c.N)
		must(enc.Encode(c))
	}
	must(f.Close())
	for i, got := range check.LeanRows("godiff-math-big-lucas", len(fixtures), strings.NewReader(input.String())) {
		altered := map[string]string{"false": "true", "true": "false"}[fixtures[i].Want]
		if got != fixtures[i].Want || got == altered {
			log.Fatalf("row %d: Lean %q, literal %q, altered %q", i, got, fixtures[i].Want, altered)
		}
	}
	must(os.Setenv("GOLEAN_BIG_LUCAS", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanLucas", "difftest/math/big/lucas/testdata/lucas_test.go"))
	fmt.Printf("passed %d literal Lucas verdicts and rejected %d altered verdicts\n", len(fixtures), len(fixtures))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
