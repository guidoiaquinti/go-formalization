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
	Input    []byte
	Min, Max int
	Want     string
}

func main() {
	f, err := os.CreateTemp("", "golean-time-zone-lexical-*")
	must(err)
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			fmt.Fprint(&input, strconv.IntSize, " ", c.Min, " ", c.Max)
			for _, b := range c.Input {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-time-zone-lexical", len(rows), &input) {
			c := rows[i]
			c.Want = got
			must(enc.Encode(c))
		}
		fmt.Printf("%s: %d Lean rows recorded\n", label, len(rows))
	}
	var fixed []fixture
	for i := range 256 {
		fixed = append(fixed, fixture{Input: []byte{byte(i)}, Min: 0, Max: 23})
	}
	bounds := [][2]int{{0, 23}, {1, 59}, {0, 168}, {math.MinInt, math.MaxInt}, {5, -5}, {math.MaxInt, math.MaxInt}}
	for _, sample := range []string{"", "<>", "<X>12", "éZ+4", "ChSTx", "MeSTx", "GMT", "GMT+00x", "GMT-24", "GMT+23",
		"+00", "+0", "+23", "-24", "AST", "ABCDE", "ABCDETF", "ABCDT", "WITA", "-168:59:59x", "169", "7:60", "6:3:", "07:003",
		"9223372036854775809", "18446744073709551615x", "<\xff>9"} {
		for end := 0; end <= len(sample); end++ {
			for _, bounds := range bounds {
				fixed = append(fixed, fixture{Input: []byte(sample[:end]), Min: bounds[0], Max: bounds[1]})
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		rows := make([]fixture, 20000)
		for i := range rows {
			buf := make([]byte, rng.Intn(33))
			rng.Read(buf)
			if i%2 == 0 {
				const alphabet = "01234567890000ABCMTWITz+-:<>"
				for j := range buf {
					buf[j] = alphabet[int(buf[j])%len(alphabet)]
				}
			}
			b := bounds[rng.Intn(len(bounds))]
			rows[i] = fixture{Input: buf, Min: b[0], Max: b[1]}
		}
		compare(fmt.Sprint("seed ", seed), rows)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_ZONE_LEXICAL", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanZoneLexical", "difftest/time/zone-lexical/testdata/export_test.go",
		"difftest/time/zone-lexical/testdata/zone_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
