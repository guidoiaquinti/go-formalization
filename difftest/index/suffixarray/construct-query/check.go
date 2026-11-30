package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Data             []byte
	Nil              bool
	Threshold, Limit int
	Want             string
}

func main() {
	f, err := os.CreateTemp("", "golean-suffix-construct-query-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			nilData := 0
			if c.Nil {
				nilData = 1
			}
			fmt.Fprint(&input, strconv.IntSize, " ", c.Threshold, " ", nilData, " ", c.Limit)
			for _, b := range c.Data {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		for i, want := range check.LeanRows("godiff-suffixarray-construct-query", len(rows), &input) {
			row := rows[i]
			row.Want = want
			must(enc.Encode(row))
		}
		fmt.Printf("suffix construct and query %s: %d rows\n", label, len(rows))
	}
	var fixed []fixture
	for width := range 8 {
		for cells := range 1 << width {
			data := make([]byte, width)
			for i := range data {
				data[i] = 'a' + byte((cells>>i)&1)
			}
			for _, threshold := range []int{-1, width, width - 1} {
				for _, limit := range []int{-2, 0, 1, 2, 9} {
					fixed = append(fixed, fixture{Data: data, Threshold: threshold, Limit: limit})
				}
			}
		}
	}
	fixed = append(fixed, fixture{Nil: true, Threshold: 0, Limit: -1}, fixture{Nil: true, Threshold: -1, Limit: 1})
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				data := make([]byte, rng.Intn(41))
				for j := range data {
					if i%3 == 0 {
						data[j] = byte(rng.Intn(256))
					} else {
						data[j] = []byte{'a', 'b', 'c', 0, 255}[rng.Intn(5)]
					}
				}
				rows[i] = fixture{Data: data, Threshold: rng.Intn(len(data)+2) - 1, Limit: rng.Intn(12) - 2}
			}
			compare(fmt.Sprintf("%d/%d", seed, block), rows)
		}
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_SUFFIX_CONSTRUCT_QUERY", f.Name()))
	must(check.TestInPackage("index/suffixarray", "TestGoLeanSuffixConstructQuery", "difftest/index/suffixarray/construct-query/testdata/query_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
