package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Terminal, Depth, NestedCache, RootCache, Prelinked, Nonalias int
	Want                                                         string
}

func expected(c fixture) string {
	rhs := c.Terminal
	if c.Depth > 0 {
		rhs = 19 + c.Depth
	}
	linked := 10
	if c.Prelinked != 0 {
		linked = 9
	}
	private := c.RootCache
	if private == 0 {
		private = c.Terminal
	}
	public, cache := private, private
	if c.Nonalias != 0 {
		public, cache = c.Terminal, 0
	}
	named := 0
	if public == 2 {
		named = 2
	}
	return fmt.Sprintf("1|10|%d|%d|%d|%d|%d|%d|%d|%d|%d", rhs, c.Terminal, linked, public, cache, private, private, private, named)
}

func main() {
	f, err := os.CreateTemp("", "golean-alias-resolution-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	var wants []string
	for terminal := range 5 {
		for depth := range 5 {
			for nested := range 2 {
				for root := range 5 {
					for linked := range 2 {
						for nonalias := range 2 {
							c := fixture{Terminal: terminal, Depth: depth, NestedCache: nested, RootCache: root, Prelinked: linked, Nonalias: nonalias}
							c.Want = expected(c)
							wants = append(wants, c.Want)
							must(enc.Encode(c))
							fmt.Fprintln(&input, terminal, depth, nested, root, linked, nonalias)
						}
					}
				}
			}
		}
	}
	must(f.Close())
	for i, got := range check.LeanRows("godiff-go-types-alias-resolution", len(wants), &input) {
		if got != wants[i] {
			log.Fatalf("row %d: Lean %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("%d exhaustive Lean alias resolution receipts\n", len(wants))
	must(os.Setenv("GOLEAN_ALIAS_RESOLUTION", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanAliasResolution", "difftest/go/types/alias-resolution/testdata/alias_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
