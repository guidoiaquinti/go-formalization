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
	Input     []byte
	Index     int
	Separator byte
	Fixed     bool
	Want      string
}

func main() {
	f, err := os.CreateTemp("", "golean-time-parse-components-*")
	must(err)
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	compare := func(name string, rows []fixture) {
		var input bytes.Buffer
		for _, r := range rows {
			fixed := 0
			if r.Fixed {
				fixed = 1
			}
			fmt.Fprint(&input, strconv.IntSize, " ", r.Index, " ", r.Separator, " ", fixed)
			for _, b := range r.Input {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-time-parse-components", len(rows), &input) {
			r := rows[i]
			r.Want = got
			must(enc.Encode(r))
		}
		fmt.Printf("%s: %d Lean rows recorded\n", name, len(rows))
	}
	samples := []string{"", " ", " \t ", "+", "-", "+00", "-00", "123.", "12x", "7", "\xff0",
		"9223372036854775807", "9223372036854775808", "9223372036854775809", "92233720368547758080",
		"-9223372036854775808", "+9223372036854775808", "0009223372036854775808"}
	var fixed []fixture
	for sep := range 256 {
		for i, s := range samples {
			for j, index := range []int{math.MinInt, -1, 0, 1, len(s) - 1, len(s), math.MaxInt} {
				fixed = append(fixed, fixture{Input: []byte(s), Index: index, Separator: byte(sep), Fixed: (i+j)%2 == 0})
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		rows := make([]fixture, 20000)
		for i := range rows {
			raw := make([]byte, rng.Intn(32))
			rng.Read(raw)
			if i%2 == 0 {
				const digits = "0123456789000.+- \t"
				for j := range raw {
					raw[j] = digits[int(raw[j])%len(digits)]
				}
			}
			rows[i] = fixture{Input: raw, Index: rng.Intn(len(raw)+4) - 2, Separator: byte(rng.Uint32()), Fixed: i%2 == 0}
		}
		compare(fmt.Sprint("seed ", seed), rows)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_PARSE_COMPONENTS", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanParseComponents", "difftest/time/parse-components/testdata/export_test.go",
		"difftest/time/parse-components/testdata/parse_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
