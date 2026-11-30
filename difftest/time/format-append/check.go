package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Back                                []byte
	Length, Value, Width, Nanos, Format int
	Want                                string
}

func main() {
	f, err := os.CreateTemp("", "golean-time-format-append-*")
	must(err)
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	compare := func(label string, cases []fixture) {
		var input bytes.Buffer
		for _, c := range cases {
			fmt.Fprint(&input, strconv.IntSize, " ", c.Length, " ", c.Value, " ", c.Width, " ", c.Nanos, " ", c.Format)
			for _, b := range c.Back {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-time-format-append", len(cases), &input) {
			c := cases[i]
			c.Want = got
			must(enc.Encode(c))
		}
		fmt.Printf("%s: %d Lean rows recorded\n", label, len(cases))
	}
	values := []int{math.MinInt, -10000, -9, 0, 7, 99, 100, 9999, 10000, math.MaxInt}
	widths := []int{0, 1, 2, 3, 4, 9, 19, 24}
	nanos := []int{0, 1, 9, 10, 100, 100000000, 120300000, 999999999}
	var fixed []fixture
	for i, value := range values {
		for j, width := range widths {
			for k, cap := range []int{0, 1, 2, 3, 4, 7, 9, 10, 11, 16, 24, 32} {
				for digits := range 12 {
					for _, code := range []int{34, 35} {
						raw := bytes.Repeat([]byte{0xa5}, cap)
						move := (i + j + k) % (cap + 1)
						format := code | digits<<16 | ((i+j)%2)<<28
						fixed = append(fixed, fixture{Back: raw, Length: move, Value: value, Width: width,
							Nanos: nanos[(i+j+digits)%len(nanos)], Format: format})
					}
				}
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		cases := make([]fixture, 20000)
		for i := range cases {
			raw := make([]byte, rng.Intn(40))
			rng.Read(raw)
			code := int(rng.Uint64())
			if i%2 == 0 {
				code = 35 | rng.Intn(12)<<16 | (i%3)<<28
			}
			cases[i] = fixture{Back: raw, Length: rng.Intn(len(raw) + 1), Value: int(rng.Uint64()),
				Width: rng.Intn(32), Nanos: rng.Intn(1000000000), Format: code}
		}
		compare(fmt.Sprint("seed ", seed), cases)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_FORMAT_APPEND", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanFormatAppend", "difftest/time/format-append/testdata/export_test.go",
		"difftest/time/format-append/testdata/format_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
