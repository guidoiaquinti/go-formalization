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
	Word uint64
	Want string
}

func main() {
	rows := []fixture{
		{0x8000000000000000, "false|true|false"},
		{0x0000000000000001, "false|true|false"},
		{0xffefffffffffffff, "false|true|false"},
		{0x7ff0000000000000, "false|false|true"},
		{0xfff0000000000000, "false|false|true"},
		{0x7ff0000000000042, "true|false|false"},
		{0xfff8000000000042, "true|false|false"},
	}
	file, err := os.CreateTemp("", "golean-runtime-float-classes-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	encoder := gob.NewEncoder(file)
	var input bytes.Buffer
	for _, row := range rows {
		fmt.Fprintln(&input, row.Word)
		must(encoder.Encode(row))
	}
	must(file.Close())
	results := check.LeanRows("godiff-runtime-float-classes", len(rows), &input)
	for i, got := range results {
		if got != rows[i].Want {
			log.Fatalf("row %d: Lean got %q, want %q", i, got, rows[i].Want)
		}
	}
	mutants := []struct {
		row, field int
		wrong      string
	}{
		{3, 0, "true"},  // NaN includes infinity
		{5, 0, "false"}, // require the quiet bit
		{0, 1, "false"}, // exclude negative zero from finite inputs
		{1, 1, "false"}, // exclude subnormals
		{4, 1, "true"},  // define finite by just !isNaN(x)
		{4, 2, "false"}, // require positive infinity
		{6, 2, "true"},  // treat all non-finite words as infinity
	}
	for _, m := range mutants {
		if strings.Split(results[m.row], "|")[m.field] == m.wrong {
			log.Fatalf("row %d field %d accepted altered outcome %q", m.row, m.field, m.wrong)
		}
	}
	must(os.Setenv("GOLEAN_RUNTIME_FLOAT_CLASSES", file.Name()))
	const data = "difftest/runtime/float-classes/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanFloatClasses", data+"export_test.go", data+"classes_test.go"))
	fmt.Printf("Runtime float classifications: %d fixed Go and Lean fixtures rejected %d altered outputs\n", len(rows), len(mutants))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
