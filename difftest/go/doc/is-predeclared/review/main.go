package main

import (
	"fmt"
	"go/doc"
	"go/types"
	"log"
	"strings"
)

func main() {
	fixtures := []struct {
		name string
		want bool
	}{
		{"any", true},
		{"clear", true},
		{"max", true},
		{"nil", true},
		{"iota", true},
		{"INT", false},
		{"len\x00", false},
		{"range", false},
		{"Sizeof", false},
	}
	typeOnlyFailures, caseFoldFailures := 0, 0
	for _, fixture := range fixtures {
		got := doc.IsPredeclared(fixture.name)
		if got != fixture.want {
			log.Fatalf("IsPredeclared(%q) = %t, want %t", fixture.name, got, fixture.want)
		}
		_, typeOnly := types.Universe.Lookup(fixture.name).(*types.TypeName)
		if typeOnly != fixture.want {
			typeOnlyFailures++
		}
		if doc.IsPredeclared(strings.ToLower(fixture.name)) != fixture.want {
			caseFoldFailures++
		}
	}
	if typeOnlyFailures != 4 || caseFoldFailures != 1 {
		log.Fatalf("mutant failures: type-only=%d, case-fold=%d, want 4 and 1", typeOnlyFailures, caseFoldFailures)
	}
	fmt.Println("IsPredeclared controls distinguish the full universe from a type-only or case-insensitive lookup")
}
