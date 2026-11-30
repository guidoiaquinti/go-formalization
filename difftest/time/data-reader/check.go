package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
	"log"
	"math"
	"math/rand"
	"os"
	"strconv"
)

type fixture struct {
	Raw         []byte
	Count       int
	Nil, Sticky bool
	Want        string
}

func flag(b bool) int {
	if b {
		return 1
	}
	return 0
}
func main() {
	f, err := os.CreateTemp("", "golean-time-data-reader-*")
	must(err)
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			fmt.Fprint(&input, strconv.IntSize, " ", c.Count, " ", flag(c.Nil), " ", flag(c.Sticky))
			for _, b := range c.Raw {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-time-data-reader", len(rows), &input) {
			c := rows[i]
			c.Want = got
			must(enc.Encode(c))
		}
		fmt.Printf("%s: %d Lean rows recorded\n", label, len(rows))
	}
	var fixed []fixture
	for i := range 256 {
		for _, length := range []int{0, 1, 2, 3, 4, 5, 7, 8, 9} {
			p := bytes.Repeat([]byte{byte(i)}, length)
			for _, count := range []int{math.MinInt, -1, 0, 1, 2, 4, 8, length, length + 1, math.MaxInt} {
				fixed = append(fixed, fixture{Raw: p, Count: count, Nil: length == 0 && i%2 == 0, Sticky: i%3 == 0})
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		rows := make([]fixture, 20000)
		for i := range rows {
			b := make([]byte, rng.Intn(30))
			rng.Read(b)
			rows[i] = fixture{Raw: b, Count: rng.Intn(37) - 5, Nil: len(b) == 0 && i%2 == 0, Sticky: i%3 == 0}
		}
		compare(fmt.Sprint("seed ", seed), rows)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_DATA_READER", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanDataReader", "difftest/time/data-reader/testdata/export_test.go",
		"difftest/time/data-reader/testdata/reader_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
