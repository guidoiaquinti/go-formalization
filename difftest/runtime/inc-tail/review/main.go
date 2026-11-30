package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Word uint64
	Want string
}

func main() {
	rows := []fixture{
		{0x1234567800000000, "returned 1311768464867721217"},
		{0xfffffffe, "returned 4294967295"},
		{0x12345678ffffffff, "fatal 305419897 0"},
		{math.MaxUint64, "fatal 0 0"},
	}
	file, err := os.CreateTemp("", "golean-inc-tail-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	encoder := gob.NewEncoder(file)
	var input bytes.Buffer
	for _, c := range rows {
		fmt.Fprintln(&input, c.Word)
		must(encoder.Encode(c))
	}
	must(file.Close())
	got := check.LeanRows("godiff-runtime-inc-tail", len(rows), &input)
	for i, result := range got {
		if result != rows[i].Want {
			log.Fatalf("row %d got %q, want %q", i, result, rows[i].Want)
		}
	}
	mutations := []struct {
		row   int
		wrong string
	}{
		{0, "returned 1311768464867721216"},
		{1, "fatal 0 4294967295"},
		{2, "fatal 305419896 0"},
		{3, "returned 0"},
	}
	for _, m := range mutations {
		if got[m.row] == m.wrong {
			log.Fatalf("row %d accepted %q", m.row, m.wrong)
		}
	}
	must(os.Setenv("GOLEAN_INC_TAIL_ROWS", file.Name()))
	const data = "difftest/runtime/inc-tail/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanIncTail", data+"export_test.go", data+"inc_tail_test.go"))
	fmt.Printf("Runtime incTail: %d fixed Go and Lean fixtures rejected %d altered outputs\n", len(rows), len(mutations))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
