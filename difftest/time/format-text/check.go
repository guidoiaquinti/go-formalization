package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	N, Count       int
	A, B, C, Value []byte
	Want           string
}

func main() {
	f, err := os.CreateTemp("", "golean-time-format-text-*")
	must(err)
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	compare := func(label string, cases []fixture) {
		var input bytes.Buffer
		for _, c := range cases {
			fmt.Fprint(&input, c.N, " ", c.Count, " ", len(c.A), " ", len(c.B), " ", len(c.C))
			for _, data := range [][]byte{c.A, c.B, c.C, c.Value} {
				for _, v := range data {
					fmt.Fprint(&input, " ", v)
				}
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-time-format-text", len(cases), &input) {
			c := cases[i]
			c.Want = got
			must(enc.Encode(c))
		}
		fmt.Printf("%s: %d Lean rows recorded\n", label, len(cases))
	}
	for block := range 16 {
		cases := make([]fixture, 0, 4096)
		for a := block * 16; a < (block+1)*16; a++ {
			for b := range 256 {
				cases = append(cases, fixture{N: b%24 - 4, Count: 2, A: []byte{byte(a)}, B: []byte{byte(b)}, Value: []byte{byte(b)}})
			}
		}
		compare(fmt.Sprintf("byte block %d", block), cases)
	}
	var fixed []fixture
	prefixes := []string{"", " ", "  ", "x", "x  y", "JaN", "January", "A\xff", "\t", "ABC", "ab"}
	values := []string{"", " ", "x", "x y!", "x y", "x  z", "January/31", "JUNE", "jan", "abz", "ab", "A\xff!", "\t!"}
	for _, prefix := range prefixes {
		for _, value := range values {
			for _, number := range []int{math.MinInt, -1, 0, 1, 6, 7, 12, 13, math.MaxInt} {
				fixed = append(fixed, fixture{N: number, Count: 3, A: []byte(prefix), B: []byte("January"), C: []byte("jan"), Value: []byte(value)})
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		cases := make([]fixture, 20000)
		for i := range cases {
			word := func() []byte {
				b := make([]byte, rng.Intn(20))
				rng.Read(b)
				if i%2 == 0 {
					const alphabet = "AaBbCc    019!\t"
					for j := range b {
						b[j] = alphabet[int(b[j])%len(alphabet)]
					}
				}
				return b
			}
			value := word()
			a, b, c := word(), word(), word()
			if i%3 == 0 {
				a = value[:rng.Intn(len(value)+1)]
			}
			cases[i] = fixture{N: int(rng.Uint64()), Count: rng.Intn(4), A: a, B: b, C: c, Value: value}
		}
		compare(fmt.Sprint("seed ", seed), cases)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_FORMAT_TEXT", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanFormatText", "difftest/time/format-text/testdata/export_test.go",
		"difftest/time/format-text/testdata/text_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
