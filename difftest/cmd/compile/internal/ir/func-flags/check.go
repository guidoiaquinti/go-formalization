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
	var input, want strings.Builder
	for flags := range wordCount {
		fmt.Fprintln(&input, flags)
		for _, bit := range []uint{0, 1, 2, 3, 4, 6, 7, 8, 9, 10} {
			want.WriteByte(byte('0' + flags>>bit&1))
		}
		want.WriteByte('\n')
	}
	expectations := want.String()
	rows := strings.Split(strings.TrimSuffix(expectations, "\n"), "\n")
	for i, got := range check.LeanRows("godiff-compiler-ir-func-flags", wordCount, strings.NewReader(input.String())) {
		if got != rows[i] {
			log.Fatalf("flag word %#x: Lean gave %q, want %q", i, got, rows[i])
		}
	}
	f, err := os.CreateTemp("", "golean-ir-func-flags-*")
	must(err)
	defer os.Remove(f.Name())
	_, err = f.WriteString(expectations)
	must(err)
	must(f.Close())
	must(os.Setenv("GOLEAN_IR_FUNC_FLAGS_EXPECTATIONS", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/ir", "TestGoLeanFuncFlags", "difftest/cmd/compile/internal/ir/func-flags/testdata/flags_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
