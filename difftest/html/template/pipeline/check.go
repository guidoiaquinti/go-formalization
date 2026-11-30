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

type fixture struct {
	Arguments []int
	Want      string
}

func main() {
	var cases []fixture
	add := func(words ...int) {
		cases = append(cases, fixture{Arguments: words})
	}
	for a := 0; a < 19; a++ {
		for b := 0; b < 19; b++ {
			add(0, a, b)
			add(2, a, b)
			add(2, -a, -b)
			add(3, 91, 1, a, b)
			add(3, -32, 2, a, 0, b, 2, b, 6)
		}
		for _, pos := range []int{-100, -1, 0, 1, 255, 65536} {
			add(1, a, pos)
		}
		add(2, a)
	}
	for state := range 256 {
		for _, attr := range []int{0, 1, 2, 3, 4, 5, 6, 7, 127, 255} {
			add(4, state, attr, 1, 3, 2, 4, 81, 43, -7)
		}
	}
	boundaries := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			switch i % 5 {
			case 0:
				add(0, r.Intn(30), r.Intn(30))
			case 1:
				add(1, r.Intn(30), r.Intn(131072)-65536)
			case 2:
				words := []int{2, r.Intn(39) - 19}
				for range r.Intn(6) {
					words = append(words, r.Intn(39)-19)
				}
				add(words...)
			case 3:
				lenBefore := r.Intn(6)
				words := []int{3, r.Intn(131072) - 65536, lenBefore}
				for j := range lenBefore {
					next := 2 + r.Intn(33) - 16
					if j == lenBefore-1 && i%3 == 0 {
						next = r.Intn(2)
					} else if next == 0 || next == 1 {
						next = 2
					}
					words = append(words, next)
				}
				for range r.Intn(9) {
					words = append(words, r.Intn(19))
				}
				add(words...)
			default:
				add(4, r.Intn(9), r.Intn(12), r.Intn(256), r.Intn(256), r.Intn(256), r.Intn(256),
					1+r.Intn(400), 1+r.Intn(400), r.Intn(128)-64)
			}
		}
	}
	var input bytes.Buffer
	for _, c := range cases {
		for i, v := range c.Arguments {
			if i > 0 {
				input.WriteByte(' ')
			}
			fmt.Fprint(&input, v)
		}
		input.WriteByte('\n')
	}
	for i, row := range check.LeanRows("godiff-html-template-pipeline", len(cases), &input) {
		cases[i].Want = row
	}
	f, err := os.CreateTemp("", "template-pipeline-*.gob")
	must(err)
	defer os.Remove(f.Name())
	must(gob.NewEncoder(f).Encode(cases))
	must(f.Close())
	must(os.Setenv("GOLEAN_HTML_PIPELINE", f.Name()))
	must(check.TestInPackage("html/template", "TestGoLeanPipeline", "difftest/html/template/pipeline/testdata/pipeline_test.go"))
	fmt.Printf("%d pipeline observations, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), boundaries)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
