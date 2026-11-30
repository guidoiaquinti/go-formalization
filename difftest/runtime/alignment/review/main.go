package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Width int
	N, A  uint64
	Want  string
}

func main() {
	cases := []fixture{
		{32, math.MaxUint32, 2, "0|true"},
		{64, math.MaxUint64, 2, "0|true"},
		{32, 5, 3, "5|false"},
		{64, 5, 3, "5|false"},
		{32, 99, 0, "0|true"},
		{64, 99, 0, "0|true"},
		{32, 0, 1 << 31, "0|true"},
		{64, 0, 1 << 63, "0|true"},
	}
	file, err := os.CreateTemp("", "golean-runtime-alignment-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	encoder := gob.NewEncoder(file)
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprintln(&input, c.Width, c.N, c.A)
		if c.Width == strconv.IntSize {
			must(encoder.Encode(c))
		}
	}
	must(file.Close())
	for i, modeled := range check.LeanRows("godiff-runtime-alignment", len(cases), &input) {
		if modeled != cases[i].Want {
			log.Fatalf("review fixture %d: Lean got %q, want %q", i, modeled, cases[i].Want)
		}
	}
	must(os.Setenv("GOLEAN_RUNTIME_ALIGNMENT", file.Name()))
	const data = "difftest/runtime/alignment/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanAlignment", data+"export_test.go", data+"alignment_test.go"))
	rejected := [2]int{}
	for _, c := range cases {
		fields := strings.Split(c.Want, "|")
		// Arithmetic ceiling alignment assumes an ordinary nonzero divisor.
		if c.A != 0 && strconv.FormatUint(((c.N/c.A)+uint64(boolInt(c.N%c.A != 0)))*c.A, 10) != fields[0] {
			rejected[0]++
		}
		// The mathematical predicate often excludes the zero word.
		if strconv.FormatBool(c.A != 0 && c.A&(c.A-1) == 0) != fields[1] {
			rejected[1]++
		}
	}
	if rejected != [2]int{3, 2} {
		log.Fatalf("unexpected mutant rejection counts %v", rejected)
	}
	fmt.Printf("Runtime alignment: %d fixed rows, mutation rejection counts %v\n", len(cases), rejected)
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
