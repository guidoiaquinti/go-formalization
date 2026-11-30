package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Tags []int
	Want string
}

func main() {
	file, err := os.CreateTemp("", "golean-syntax-expr-shape-*.gob")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	encoder := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, row := range rows {
			for _, tag := range row.Tags {
				fmt.Fprint(&input, tag, " ")
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-compiler-syntax-expr-shape", len(rows), &input) {
			rows[i].Want = got
			must(encoder.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lean expression observations\n", label, len(rows))
	}
	var fixed []fixture
	for root := range 34 {
		for _, left := range []int{0, 1, 8, 19, 20, 22, 24, 28, 29, 30, 32, 33} {
			for _, right := range []int{0, 1, 8, 19, 20, 22, 24, 28, 29, 30, 32, 33} {
				fixed = append(fixed, fixture{Tags: []int{root, left, right, 1, 8, 1, 8}})
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				tags := make([]int, 1+rng.Intn(127))
				for j := range tags {
					tags[j] = rng.Intn(34)
					if rng.Intn(3) == 0 {
						tags[j] = 20 + rng.Intn(8)
					}
				}
				rows[i] = fixture{Tags: tags}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_SYNTAX_EXPR_SHAPE", file.Name()))
	must(check.TestInPackage("cmd/compile/internal/syntax", "TestGoLeanSyntaxExprShape",
		"difftest/cmd/compile/internal/syntax/expr-shape/testdata/shape_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
