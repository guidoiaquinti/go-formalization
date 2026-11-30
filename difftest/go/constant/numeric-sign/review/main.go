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
		X, Y int64
		Mode int
		Want string
	}{
		{0, 0, 0, "3|3|4|4|5|0|0|0|0|0|0|1|1"},
		{5, -7, 0, "3|3|4|4|5|1|1|1|1|-1|-1|1|-1"},
		{-5, 7, 0, "3|3|4|4|5|-1|-1|-1|-1|-1|-1|1|1"},
		{0, -2, 1, "3|3|4|4|5|0|0|0|0|-1|-1|panic:<nil> not numeric|panic:<nil> not numeric"},
		{0, 2, 2, "3|3|4|4|5|0|0|0|0|1|1|panic:true not numeric|panic:true not numeric"},
		{-9223372036854775808, 0, 0, "3|3|4|4|5|-1|-1|-1|-1|-1|-1|1|1"},
	}
	f, err := os.CreateTemp("", "golean-constant-sign-review")
	must(err)
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	var input bytes.Buffer
	for _, c := range fixed {
		fmt.Fprintln(&input, c.X, c.Y, c.Mode)
		must(enc.Encode(c))
	}
	must(f.Close())
	rows := check.LeanRows("godiff-go-constant-numeric-sign", len(fixed), &input)
	for i, got := range rows {
		if got != fixed[i].Want {
			log.Fatalf("fixture %d: Lean %q expected %q", i, got, fixed[i].Want)
		}
	}
	must(os.Setenv("GOLEAN_CONSTANT_SIGN_ROWS", f.Name()))
	must(check.TestInPackage("go/constant", "TestGoLeanNumericSign", "difftest/go/constant/numeric-sign/testdata/sign_test.go"))
	must(check.TestInPackage("go/constant", "TestGoLeanSignReview", "difftest/go/constant/numeric-sign/review/testdata/review_test.go"))
	mutations := []struct {
		name        string
		row, column int
		result      string
	}{
		{"int64 Kind reports Unknown", 0, 0, "0"},
		{"big integer Kind reports Float", 0, 1, "4"},
		{"rational Kind reports Int", 0, 2, "3"},
		{"float Kind reports Int", 0, 3, "3"},
		{"complex Kind reports Float", 0, 4, "4"},
		{"Sign adds complex component signs", 1, 9, "0"},
		{"Sign returns zero for Unknown", 0, 11, "0"},
		{"Sign suppresses wrong-kind panic", 4, 11, "0"},
	}
	for _, m := range mutations {
		if strings.Split(rows[m.row], "|")[m.column] == m.result {
			log.Fatalf("%s: mutant survived row %d", m.name, m.row)
		}
	}
	fmt.Printf("%d pinned Go and Lean numeric-sign rows rejected %d mutations; native signed-zero and panic controls passed\n", len(fixed), len(mutations))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
