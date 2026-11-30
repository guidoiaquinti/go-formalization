package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"slices"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Width  int
	Target uint32
	Values []uint32
	Want   string
}

func expected(c fixture) string {
	for i, value := range c.Values {
		if value >= c.Target {
			return fmt.Sprintf("%d %t", i, value == c.Target)
		}
	}
	return fmt.Sprintf("%d false", len(c.Values))
}

func main() {
	var cases []fixture
	for _, width := range []int{16, 32} {
		maximum := uint32((uint64(1) << width) - 1)
		for _, target := range []uint32{0, 1, 2, maximum - 1, maximum} {
			for _, values := range [][]uint32{nil, {0}, {1, 1, 1}, {0, 1, 1, 2}, {0, maximum}, {maximum, maximum}} {
				cases = append(cases, fixture{Width: width, Target: target, Values: values})
			}
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			width := 16 * (1 + i%2)
			maximum := uint32((uint64(1) << width) - 1)
			values := make([]uint32, random.Intn(65))
			for j := range values {
				values[j] = maximum & random.Uint32()
				if i%3 == 0 {
					values[j] %= 32
				}
			}
			slices.Sort(values)
			target := maximum & random.Uint32()
			if len(values) > 0 && i%4 != 0 {
				target = values[random.Intn(len(values))]
			}
			cases = append(cases, fixture{Width: width, Target: target, Values: values})
		}
	}

	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprint(&input, c.Width, " ", c.Target)
		for _, value := range c.Values {
			fmt.Fprint(&input, " ", value)
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-strconv-bsearch")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-strconv-bsearch", len(cases), &input) {
		c := cases[i]
		c.Want = expected(c)
		if lean != c.Want {
			log.Fatalf("case %+v: Lean got %q", c, lean)
		}
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_STRCONV_BSEARCH_ROWS", file.Name()))
	must(check.TestInPackage("strconv", "TestGoLeanBsearch",
		"difftest/strconv/bsearch/testdata/export_test.go",
		"difftest/strconv/bsearch/testdata/bsearch_test.go"))
	fmt.Printf("%d searches agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
