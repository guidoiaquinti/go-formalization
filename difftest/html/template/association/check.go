package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type operation struct{ Code, Owner, A, B int }
type scenario struct {
	Steps []operation
	Want  string
}

func main() {
	cases := []scenario{
		{Steps: []operation{{0, 0, 0, 0}, {3, 1, 2, 3}, {1, 1, 0, 0}, {5, 1, 0, 0}, {5, 2, 0, 0}, {4, 1, 0, 0}, {4, 2, 0, 0}}},
		{Steps: []operation{{0, 0, 2, 0}, {3, 1, 3, 4}, {2, 1, 4, 0}, {7, 1, 0, 0}, {6, 2, 0, 0}, {1, 2, 4, 0}, {6, 2, 0, 0}, {6, 3, 0, 0}, {6, 0, 0, 0}}},
		{Steps: []operation{{0, 0, 1, 0}, {0, 0, 1, 0}, {8, 0, 0, 0}, {8, 0, 2, 0}, {8, 1, 0, 0}, {8, 2, 3, 0}}},
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 20_000 {
			steps := []operation{{0, 0, random.Intn(6), 0}}
			live := 1
			for range 1 + random.Intn(18) {
				code := random.Intn(9)
				owner := 1 + random.Intn(live)
				a, b := random.Intn(6), random.Intn(5)
				if code <= 2 {
					live++
				}
				if code == 6 || code == 8 {
					owner = random.Intn(live + 1)
				}
				steps = append(steps, operation{code, owner, a, b})
			}
			cases = append(cases, scenario{Steps: steps})
		}
	}
	var input bytes.Buffer
	for _, c := range cases {
		for i, step := range c.Steps {
			if i > 0 {
				input.WriteByte(' ')
			}
			fmt.Fprintf(&input, "%d %d %d %d", step.Code, step.Owner, step.A, step.B)
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-html-template-association")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-html-template-association", len(cases), &input) {
		c := cases[i]
		c.Want = lean
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_HTML_TEMPLATE_ASSOCIATION", file.Name()))
	must(check.TestInPackage("html/template", "TestGoLeanTemplateAssociation",
		"difftest/html/template/association/testdata/association_test.go"))
	fmt.Printf("%d template association traces agree, including three boundaries and seeds 17, 2718, 65537\n", len(cases))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
