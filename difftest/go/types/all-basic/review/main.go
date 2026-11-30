package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode, Left, Right, Mask int
	Want                    string
}

func main() {
	cases := []struct {
		declaration, mutation          string
		mode, left, right, mask, field int
		expected, mutant               string
	}{
		{"allBasic", "accepts an unrestricted parameter by vacuity", 4, 0, 0, 2, 0, "false", "true"},
		{"allBasic", "accepts one matching term in a union", 7, 2, 32, 2, 0, "false", "true"},
		{"allBasic", "omits type parameter alias resolution", 8, 2, 8, 10, 0, "true", "false"},
		{"allBoolean", "accepts a mixed boolean or integer constraint", 7, 1, 2, 0, 1, "false", "true"},
		{"allInteger", "accepts float terms as integers", 7, 2, 8, 0, 2, "false", "true"},
		{"allUnsigned", "treats any integer flag as unsigned", 7, 6, 2, 0, 3, "false", "true"},
		{"allNumeric", "omits the complex flag", 7, 8, 16, 0, 4, "true", "false"},
		{"allString", "accepts any ordered basic term", 7, 32, 2, 0, 5, "false", "true"},
		{"allOrdered", "accepts complex terms", 7, 8, 16, 0, 6, "false", "true"},
		{"allNumericOrString", "excludes the string term from a parsed union", 13, 0, 0, 0, 7, "true", "false"},
	}
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprintln(&input, c.mode, c.left, c.right, c.mask)
	}
	file, err := os.CreateTemp("", "go-lean-all-basic-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	encoder := gob.NewEncoder(file)
	for i, result := range check.LeanRows("godiff-go-types-all-basic", len(cases), &input) {
		c := cases[i]
		parts := strings.Split(result, "|")
		if len(parts) != 8 || parts[c.field] != c.expected {
			log.Fatalf("%s (%s): expected %q in receipt %q", c.declaration, c.mutation, c.expected, result)
		}
		must(encoder.Encode(fixture{c.mode, c.left, c.right, c.mask, result}))
		parts[c.field] = c.mutant
		if parts[c.field] == c.expected {
			log.Fatalf("altered observation accepted: %s", c.mutation)
		}
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_ALL_BASIC", file.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanAllBasic", "difftest/go/types/all-basic/testdata/all_basic_test.go"))
	fmt.Printf("passed %d fixed fixtures and rejected %d altered observations\n", len(cases), len(cases))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
