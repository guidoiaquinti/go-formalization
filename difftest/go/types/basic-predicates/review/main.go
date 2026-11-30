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
	Mode, Flags, Mask int
	Want              string
}

func main() {
	cases := []struct {
		declaration, mutation    string
		mode, flags, mask, field int
		expected, mutant         string
	}{
		{"isValid", "uses Invalid kind instead of canonical identity", 0, 0, 0, 0, "true", "false"},
		{"isValid", "compares alias pointer before resolution", 7, 0, 0, 0, "false", "true"},
		{"hasName", "omits Basic", 2, 0, 0, 1, "true", "false"},
		{"isTypeLit", "admits aliased type parameters", 9, 0, 0, 2, "false", "true"},
		{"isTyped", "uses Underlying to find direct Basic flags", 2, 64, 0, 3, "true", "false"},
		{"isUntyped", "omits direct untyped Basic", 0, 64, 0, 4, "true", "false"},
		{"isUntypedNumeric", "admits untyped strings", 0, 64 | 32, 0, 5, "false", "true"},
		{"isTypeParam", "fails to resolve alias", 9, 0, 0, 6, "true", "false"},
		{"IsInterface", "requires a direct interface dynamic type", 11, 0, 0, 7, "true", "false"},
		{"isNonTypeParamInterface", "calls Underlying before type parameter guard", 13, 0, 0, 8, "false", "panic"},
		{"isBasic", "requires all requested flags", 1, 2, 2 | 4, 9, "true", "false"},
		{"isBoolean", "uses integer bit", 1, 1, 0, 10, "true", "false"},
		{"isInteger", "uses unsigned bit", 1, 2, 0, 11, "true", "false"},
		{"isUnsigned", "accepts signed integers", 1, 2, 0, 12, "false", "true"},
		{"isFloat", "uses complex bit", 1, 8, 0, 13, "true", "false"},
		{"isComplex", "uses float bit", 2, 16, 0, 14, "true", "false"},
		{"isNumeric", "omits complex bit", 1, 16, 0, 15, "true", "false"},
		{"isString", "requires direct Basic", 1, 32, 0, 16, "true", "false"},
		{"isIntegerOrFloat", "includes complex bit", 1, 16, 0, 17, "false", "true"},
		{"isConstType", "omits boolean bit", 2, 1, 0, 18, "true", "false"},
	}
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprintln(&input, c.mode, c.flags, c.mask)
	}
	file, err := os.CreateTemp("", "go-lean-basic-predicates-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	encoder := gob.NewEncoder(file)
	for i, result := range check.LeanRows("godiff-go-types-basic-predicates", len(cases), &input) {
		c := cases[i]
		parts := strings.Split(result, "|")
		if len(parts) != 19 || parts[c.field] != c.expected {
			log.Fatalf("%s (%s): expected %q in receipt %q", c.declaration, c.mutation, c.expected, result)
		}
		must(encoder.Encode(fixture{c.mode, c.flags, c.mask, result}))
		parts[c.field] = c.mutant
		if parts[c.field] == c.expected {
			log.Fatalf("altered observation accepted: %s", c.mutation)
		}
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_BASIC_PREDICATES", file.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanBasicPredicates", "difftest/go/types/basic-predicates/testdata/predicates_test.go"))
	fmt.Printf("passed %d fixed fixtures and rejected %d altered observations\n", len(cases), len(cases))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
