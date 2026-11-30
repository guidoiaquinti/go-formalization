package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const wordCount = 1 << 8

func main() {
	var input, fixture strings.Builder
	var want []string
	for flags := range wordCount {
		for replacement := range 2 {
			fmt.Fprintln(&input, flags, replacement)
			fields := make([]string, 7)
			for bit := range fields {
				old := flags >> bit & 1
				newWord := flags + ((replacement - old) << bit)
				fields[bit] = fmt.Sprintf("%d:%d", old, newWord)
			}
			expected := strings.Join(fields, ",")
			want = append(want, expected)
			fmt.Fprintln(&fixture, expected)
		}
	}
	for i, got := range check.LeanRows("godiff-compiler-type-flags", len(want), strings.NewReader(input.String())) {
		if got != want[i] {
			log.Fatalf("row %d: Lean gave %q, want %q", i, got, want[i])
		}
	}
	f, err := os.CreateTemp("", "golean-compiler-type-flags-*")
	must(err)
	defer os.Remove(f.Name())
	_, err = f.WriteString(fixture.String())
	must(err)
	must(f.Close())
	must(os.Setenv("GOLEAN_COMPILER_TYPE_FLAGS", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/types", "TestGoLeanTypeFlags", "difftest/cmd/compile/internal/types/type-flags/testdata/flags_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
