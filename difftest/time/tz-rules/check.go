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
	Rule, Spec   []byte
	Year, Offset int
	Fields       [5]int
	Last, Sec    int64
	Want         string
}

func main() {
	f, err := os.CreateTemp("", "golean-time-tz-rules-*")
	must(err)
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			fmt.Fprint(&input, strconv.IntSize, " ", c.Year)
			for _, v := range c.Fields {
				fmt.Fprint(&input, " ", v)
			}
			fmt.Fprint(&input, " ", c.Offset, " ", c.Last, " ", c.Sec, " ", len(c.Rule))
			for _, raw := range [][]byte{c.Rule, c.Spec} {
				for _, v := range raw {
					fmt.Fprint(&input, " ", v)
				}
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-time-tz-rules", len(rows), &input) {
			c := rows[i]
			c.Want = got
			must(enc.Encode(c))
		}
		fmt.Printf("%s: %d Lean rows recorded\n", label, len(rows))
	}
	rules := []string{"", "0", "365", "366", "J1", "J60", "J365", "J366", "M1.1.0", "M2.5.6",
		"M12.1.2/-12:30:45,x", "M3.2.0/0", "M3.6.0", "M3.1.7", "J60/168:59:59", "M3.1.2/"}
	specs := []string{"", "UTC0", "ABC3,unused", "EST5EDT", "EST5EDT4,M3.2.0,M11.1.0",
		"AEST-10AEDT,M10.1.0,M4.1.0", "<x>+2<y>-4;J40/1,300/3", "ABC1DEF,M3.1.0,M9.5.6/1", "ABC1DEF,M3.1.0,M9.5.6/1junk",
		"<>1<\xff>,0,365"}
	var fixed []fixture
	for i, rule := range rules {
		for _, spec := range specs {
			for j, year := range []int{math.MinInt, -400, -1, 0, 1, 1900, 1969, 1970, 2000, 2024, 2100, math.MaxInt} {
				for _, sec := range []int64{math.MinInt64, -1, 0, 1, 951782400, 1710068400, 1730628000, math.MaxInt64} {
					fixed = append(fixed, fixture{Rule: []byte(rule), Spec: []byte(spec), Year: year, Offset: math.MaxInt - j,
						Fields: [5]int{i % 3, 60 + j, j%5 + 1, j%12 + 1, 7200}, Last: -123, Sec: sec})
				}
			}
		}
	}
	for i := range fixed {
		if fixed[i].Fields[0] == 2 {
			fixed[i].Fields[1] %= 7
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		rows := make([]fixture, 20000)
		for i := range rows {
			rule := []byte(rules[rng.Intn(len(rules))])
			spec := []byte(specs[rng.Intn(len(specs))])
			if i%3 == 0 {
				rule = fmt.Appendf(nil, "M%d.%d.%d/%d:%d", rng.Intn(12)+1, rng.Intn(5)+1, rng.Intn(7), rng.Intn(170)-1, rng.Intn(61))
			}
			if i%5 == 0 {
				spec = fmt.Appendf(nil, "AAA%dBBB%d,%s,J%d", rng.Intn(48)-24, rng.Intn(48)-24, rule, rng.Intn(370))
			}
			if i%7 == 0 && len(spec) != 0 {
				spec = bytes.Clone(spec)
				spec[rng.Intn(len(spec))] = byte(rng.Uint32())
			}
			k, d := rng.Intn(3), rng.Intn(365)+1
			if k == 2 {
				d %= 7
			}
			when := rng.Int63n(120000000000) - 60000000000
			if i%11 == 0 {
				when = int64(rng.Uint64())
			}
			rows[i] = fixture{Rule: rule, Spec: spec, Year: int(rng.Uint64()), Offset: int(rng.Uint64()),
				Fields: [5]int{k, d, rng.Intn(5) + 1, rng.Intn(12) + 1, int(rng.Uint64())}, Last: int64(rng.Uint64()), Sec: when}
		}
		compare(fmt.Sprint("seed ", seed), rows)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_TZ_RULES", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanTZRules", "difftest/time/tz-rules/testdata/export_test.go", "difftest/time/tz-rules/testdata/zone_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
