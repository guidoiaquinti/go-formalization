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
	Terminal, Depth, NestedCache, RootCache, Prelinked, Nonalias int
	Want                                                         string
}

func main() {
	cases := []struct {
		name string
		fixture
		field  int
		mutant string
	}{
		{"NewAlias replaces existing object type", fixture{2, 1, 0, 0, 1, 0, "1|10|20|2|9|2|2|2|2|2|2"}, 4, "10"},
		{"NewAlias replaces immediate RHS with terminal", fixture{2, 1, 0, 0, 0, 0, "1|10|20|2|10|2|2|2|2|2|2"}, 2, "2"},
		{"Unalias loses typed nil", fixture{3, 0, 0, 0, 0, 1, "1|10|3|3|10|3|0|3|3|3|0"}, 5, "0"},
		{"unalias reads intermediate cache", fixture{2, 1, 1, 0, 0, 0, "1|10|20|2|10|2|2|2|2|2|2"}, 7, "9"},
		{"unalias ignores root cache", fixture{1, 1, 0, 2, 0, 0, "1|10|20|1|10|2|2|2|2|2|2"}, 7, "1"},
		{"Alias.cleanup leaves actual unset", fixture{2, 1, 0, 0, 0, 0, "1|10|20|2|10|2|2|2|2|2|2"}, 9, "0"},
		{"asNamed asserts before resolving", fixture{2, 2, 0, 0, 0, 0, "1|10|21|2|10|2|2|2|2|2|2"}, 10, "0"},
	}
	file, err := os.CreateTemp("", "go-lean-alias-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	encoder := gob.NewEncoder(file)
	var input bytes.Buffer
	for _, c := range cases {
		must(encoder.Encode(c.fixture))
		fmt.Fprintln(&input, c.Terminal, c.Depth, c.NestedCache, c.RootCache, c.Prelinked, c.Nonalias)
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_ALIAS_RESOLUTION", file.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanAliasResolution", "difftest/go/types/alias-resolution/testdata/alias_test.go"))
	for i, result := range check.LeanRows("godiff-go-types-alias-resolution", len(cases), &input) {
		c := cases[i]
		if result != c.Want {
			log.Fatalf("%s: got %q, want %q", c.name, result, c.Want)
		}
		mutant := strings.Split(result, "|")
		mutant[c.field] = c.mutant
		if strings.Join(mutant, "|") == c.Want {
			log.Fatalf("survived: %s", c.name)
		}
	}
	fmt.Printf("rejected %d altered Go and Lean alias observations\n", len(cases))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
