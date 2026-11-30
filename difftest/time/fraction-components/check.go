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
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Input                    []byte
	Code, Digits, Sep, Count int
	Want                     string
}

func main() {
	f, err := os.CreateTemp("", "golean-time-fraction-components-*")
	must(err)
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	compare := func(label string, cases []fixture) {
		var input bytes.Buffer
		for _, c := range cases {
			fmt.Fprint(&input, strconv.IntSize, " ", c.Code, " ", c.Digits, " ", c.Sep, " ", c.Count)
			for _, b := range c.Input {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-time-fraction-components", len(cases), &input) {
			c := cases[i]
			c.Want = got
			must(enc.Encode(c))
		}
		fmt.Printf("%s: %d Lean rows recorded\n", label, len(cases))
	}
	fields := []int{math.MinInt, -1, 0, 1, 3, 4095, 4096, 1 << 16, 1<<28 - 1, 1 << 28, math.MaxInt}
	samples := []string{"", "x", ".", ",", ".-", ",+", ".-1", ".+7", ".000000001", ".123456789abc",
		".123456789012345", ".1x", "9223372036854775807", "9223372036854775808",
		"9223372036854775809", "92233720368547758080x", strings.Repeat("0", 309) + "1x",
		strings.Repeat("0", 22) + "1", strings.Repeat("0", 400), "1\xff"}
	var fixed []fixture
	for i, s := range samples {
		for j, code := range fields {
			for _, count := range []int{math.MinInt, -1, 0, 1, 2, 3, 9, 10, 11, len(s), len(s) + 1, math.MaxInt} {
				for _, separator := range []int{'.', ',', 1000} {
					fixed = append(fixed, fixture{Input: []byte(s), Code: code, Digits: fields[(i+j)%len(fields)],
						Sep: separator, Count: count})
				}
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		cases := make([]fixture, 20000)
		for i := range cases {
			raw := make([]byte, rng.Intn(45))
			rng.Read(raw)
			if i%2 == 0 {
				for j := range raw {
					raw[j] = '0' + raw[j]%10
				}
			}
			if len(raw) != 0 && i%3 == 0 {
				raw[0] = byte([]int{'.', ','}[i%2])
			}
			cases[i] = fixture{Input: raw, Code: int(rng.Uint64()), Digits: int(rng.Uint64()),
				Sep: int(rng.Uint64()), Count: rng.Intn(len(raw)+5) - 2}
		}
		compare(fmt.Sprint("seed ", seed), cases)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_FRACTION_COMPONENTS", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanFractionComponents", "difftest/time/fraction-components/testdata/export_test.go",
		"difftest/time/fraction-components/testdata/fraction_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
