package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const wordCount = 1 << 16

func main() {
	var input, fixture strings.Builder
	var want []string
	positions := []uint{0, 2, 6, 7, 11, 12, 14}
	for flags := range wordCount {
		for replacement := range 2 {
			fmt.Fprintln(&input, flags, replacement)
			fields := make([]string, len(positions))
			for i, bit := range positions {
				place := 1 << bit
				old := flags / place % 2
				newWord := flags + (replacement-old)*place
				fields[i] = fmt.Sprintf("%d:%d", old, newWord)
			}
			expected := strings.Join(fields, ",")
			want = append(want, expected)
			fmt.Fprintln(&fixture, expected)
		}
	}
	for i, got := range check.LeanRows("godiff-compiler-ir-name-aux-flags", len(want), strings.NewReader(input.String())) {
		if got != want[i] {
			log.Fatalf("row %d: Lean gave %q, want %q", i, got, want[i])
		}
	}
	f, err := os.CreateTemp("", "golean-compiler-ir-name-aux-flags-*")
	must(err)
	defer os.Remove(f.Name())
	_, err = f.WriteString(fixture.String())
	must(err)
	must(f.Close())
	must(os.Setenv("GOLEAN_COMPILER_IR_NAME_AUX_FLAGS", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/ir", "TestGoLeanNameAuxFlags", "difftest/cmd/compile/internal/ir/name-aux-flags/testdata/flags_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
