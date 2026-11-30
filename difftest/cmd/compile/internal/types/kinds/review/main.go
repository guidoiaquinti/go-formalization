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
	Kind, Identity, Wanted, Dir int
	Want                        string
}

func main() {
	rows := []fixture{
		{-1, 0, 0, 0, "false|-|-|-|-|-|-|-|-|-|false|false"},
		{16, 0, 16, 1, "true|16|true|false|false|false|false|false|true|false|true|false"},
		{1, 0, 1, 2, "true|1|false|true|true|false|false|false|true|false|false|true"},
		{2, 0, 1, 3, "false|2|false|true|false|true|false|false|true|false|true|true"},
		{11, 0, 255, 1, "false|11|false|true|false|true|false|false|true|true|true|false"},
		{10, 0, 10, 2, "true|10|false|true|false|true|false|false|true|false|false|true"},
		{29, 0, 29, 0, "true|29|false|false|false|false|false|false|false|false|false|false"},
		{29, 2, 29, 3, "true|29|false|true|false|false|false|false|false|false|true|true"},
		{29, 3, 29, 1, "true|29|false|false|false|false|true|false|false|false|true|false"},
		{29, 4, 29, 2, "true|29|false|false|false|false|false|true|false|false|false|true"},
	}
	f, err := os.CreateTemp("", "golean-compile-kind-review-")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, c := range rows {
		must(enc.Encode(c))
		fmt.Fprintln(&input, c.Kind, c.Identity, c.Wanted, c.Dir)
	}
	must(f.Close())
	got := check.LeanRows("godiff-compiler-type-kinds", len(rows), &input)
	for i, actual := range got {
		if actual != rows[i].Want {
			log.Fatalf("row %d got %q expected %q", i, actual, rows[i].Want)
		}
	}
	mutants := []struct {
		row, field int
		wrong      string
	}{
		{0, 0, "true"}, {4, 1, "10"}, {1, 2, "false"}, {7, 3, "false"}, {3, 4, "true"}, {4, 5, "false"},
		{8, 6, "false"}, {9, 7, "false"}, {7, 8, "true"}, {5, 9, "true"}, {1, 10, "false"}, {2, 11, "false"},
	}
	for i, m := range mutants {
		if strings.Split(got[m.row], "|")[m.field] == m.wrong {
			log.Fatalf("accepted mutant %d", i)
		}
	}
	must(os.Setenv("GOLEAN_COMPILER_TYPE_KINDS", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/types", "TestGoLeanCompilerTypeKinds", "difftest/cmd/compile/internal/types/kinds/testdata/kinds_test.go"))
	fmt.Printf("compiler kind review: %d pinned Go/Lean fixtures and %d mutants rejected\n", len(rows), len(mutants))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
