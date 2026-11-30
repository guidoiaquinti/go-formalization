package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Input, Msg, Layout, LayoutElem, ValueElem []byte
	Want                                      string
}

func main() {
	f, err := os.CreateTemp("", "golean-time-duration-parse-*")
	must(err)
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	compare := func(label string, cases []fixture) {
		var input bytes.Buffer
		for _, c := range cases {
			fmt.Fprint(&input, len(c.Input), " ", len(c.Msg), " ", len(c.Layout), " ", len(c.LayoutElem))
			for _, field := range [][]byte{c.Input, c.Msg, c.Layout, c.LayoutElem, c.ValueElem} {
				for _, b := range field {
					fmt.Fprint(&input, " ", b)
				}
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-time-duration-parse", len(cases), &input) {
			c := cases[i]
			c.Want = got
			must(enc.Encode(c))
		}
		fmt.Printf("%s: %d Lean rows recorded\n", label, len(cases))
	}
	var fixed []fixture
	for b := range 256 {
		fixed = append(fixed, fixture{Input: []byte{byte(b)}, Layout: []byte{byte(b)}, ValueElem: []byte{0, byte(b)}})
	}
	for _, v := range []string{"", "0", "00", "1", "-0", "-", "+", ".", "1h2m3.004s", "1.s", ".1s", ".s", "1.2.3s",
		"9223372036854775807ns", "9223372036854775808ns", "-9223372036854775808ns", "-9223372036854775809ns",
		"2562047h47m16.854775807s", "2562047h47m16.854775808s", "-2562047h47m16.854775808s", "1µs", "1μs",
		"1\xff", "0." + strings.Repeat("0", 330) + "1h", "0.999999999999999999999999h", "1s\n", "1s\x7f"} {
		for _, msg := range []string{"", " custom\xff"} {
			fixed = append(fixed, fixture{Input: []byte(v), Msg: []byte(msg), Layout: []byte("\"2006"), LayoutElem: []byte("é"), ValueElem: []byte("\xff")})
		}
	}
	compare("boundaries", fixed)
	units := []string{"ns", "us", "µs", "μs", "ms", "s", "m", "h", "unknown", "", "\xff"}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		cases := make([]fixture, 20000)
		for i := range cases {
			raw := func() []byte { b := make([]byte, rng.Intn(15)); rng.Read(b); return b }
			value := raw()
			if i%3 != 0 {
				value = nil
				if i%3 == 1 {
					value = append(value, '-')
				}
				for range 1 + rng.Intn(4) {
					if rng.Intn(3) != 0 {
						value = fmt.Appendf(value, "%d", rng.Int63n(10000000))
					}
					if rng.Intn(3) != 0 {
						value = append(value, '.')
						for range rng.Intn(30) {
							value = append(value, '0'+byte(rng.Intn(10)))
						}
					}
					value = append(value, units[rng.Intn(len(units))]...)
				}
			}
			var message []byte
			if i%2 == 0 {
				message = raw()
			}
			cases[i] = fixture{Input: value, Msg: message, Layout: raw(), LayoutElem: raw(), ValueElem: raw()}
		}
		compare(fmt.Sprint("seed ", seed), cases)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_DURATION_PARSE", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanDurationParse", "difftest/time/duration-parse/testdata/export_test.go",
		"difftest/time/duration-parse/testdata/duration_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
