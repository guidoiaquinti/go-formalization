package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	fixed := []struct {
		A, B int
		X, Y int64
		Want string
	}{
		{0, 8, -3, 7, "0|u|u|u|u|u"},
		{8, 0, -3, 7, "-1|panic|panic|panic|panic|u"},
		{3, 4, -35, 19, "4|(3:-35,4:19)|(1:0,3:-35)|3:-35|1:0|(3:-35,1:0)"},
		{5, 2, -99, 81, "6|((2:-99,(3:-99,4:-99)),2:81)|panic|2:-99|(3:-99,4:-99)|(2:-99,(3:-99,4:-99))"},
		{9, 1, -3, 7, "1|(typedNilString,1:7)|panic|panic|panic|u"},
		{2, 9, -3, 7, "3|(2:-3,typedNilString)|(1:0,2:-3)|2:-3|1:0|(2:-3,1:0)"},
		{4, 0, -3, 7, "5|u|(1:0,4:-3)|4:-3|1:0|(4:-3,1:0)"},
		{6, 7, -3, 7, "1|(6:-3,7:7)|panic|panic|panic|u"},
	}
	f, err := os.CreateTemp("", "golean-complex-components-review")
	must(err)
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	var input bytes.Buffer
	for _, c := range fixed {
		fmt.Fprintln(&input, c.A, c.B, c.X, c.Y)
		must(enc.Encode(c))
	}
	must(f.Close())
	rows := check.LeanRows("godiff-go-constant-complex-components", len(fixed), &input)
	for i, got := range rows {
		if got != fixed[i].Want {
			log.Fatalf("fixture %d: Lean %q, expected %q", i, got, fixed[i].Want)
		}
	}
	must(os.Setenv("GOLEAN_COMPLEX_COMPONENT_ROWS", f.Name()))
	must(check.TestInPackage("go/constant", "TestGoLeanComplexComponents", "difftest/go/constant/complex-components/testdata/components_test.go"))
	mutations := []struct {
		name        string
		row, column int
		result      string
	}{
		{"ord ranks nil as Unknown", 1, 0, "0"},
		{"makeComplex ignores an unknown imaginary component", 6, 1, "(4:-3,u)"},
		{"MakeImag puts the argument in the real component", 2, 2, "(3:-35,1:0)"},
		{"Real extracts the imaginary component", 3, 3, "(3:-99,4:-99)"},
		{"Imag extracts the real component", 3, 4, "2:-99"},
		{"ToComplex discards an existing imaginary component", 3, 5, "(2:-99,1:0)"},
	}
	for _, m := range mutations {
		if strings.Split(rows[m.row], "|")[m.column] == m.result {
			log.Fatalf("%s: mutant survived row %d", m.name, m.row)
		}
	}
	fmt.Printf("%d pinned Go and Lean complex dispatch rows rejected %d mutations\n", len(fixed), len(mutations))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
