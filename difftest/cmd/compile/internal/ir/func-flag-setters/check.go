package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var input, fixture strings.Builder
	var want []string
	positions := []uint{0, 1, 2, 3, 4, 6, 7, 8, 9, 10}
	for flags := range 1 << 16 {
		for replacement := range 2 {
			fmt.Fprintln(&input, flags, replacement)
			fields := make([]string, len(positions))
			for i, bit := range positions {
				place := 1 << bit
				old := flags / place % 2
				fields[i] = strconv.Itoa(flags + (replacement-old)*place)
			}
			expected := strings.Join(fields, ",")
			want = append(want, expected)
			fmt.Fprintln(&fixture, expected)
		}
	}
	for i, got := range check.LeanRows("godiff-compiler-ir-func-flag-setters", len(want), strings.NewReader(input.String())) {
		if got != want[i] {
			log.Fatalf("row %d: Lean gave %q, want %q", i, got, want[i])
		}
	}
	f, err := os.CreateTemp("", "golean-compiler-func-flag-setters-*")
	must(err)
	defer os.Remove(f.Name())
	_, err = f.WriteString(fixture.String())
	must(err)
	must(f.Close())
	must(os.Setenv("GOLEAN_COMPILER_FUNC_FLAG_SETTERS", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/ir", "TestGoLeanFuncFlagSetters", "difftest/cmd/compile/internal/ir/func-flag-setters/testdata/flags_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
