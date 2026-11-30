package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"time"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Raw              []byte
	Mode, West, East int
	Want             string
}

func main() {
	f, err := os.CreateTemp("", "golean-time-rfc3339-decode-*")
	must(err)
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			fmt.Fprint(&input, strconv.IntSize, " ", c.Mode, " ", c.West, " ", c.East)
			for _, b := range c.Raw {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-time-rfc3339-decode", len(rows), &input) {
			c := rows[i]
			c.Want = got
			must(enc.Encode(c))
		}
		fmt.Printf("%s: %d Lean rows recorded\n", label, len(rows))
	}
	var fixed []fixture
	for _, raw := range []string{"1970-01-01T00:00:00Z", "1970-01-01T00:00:00+00:00",
		"1969-12-31T23:59:59-01:00", "2000-02-29T23:59:59.12345678901+23:59", "1900-02-29T00:00:00Z",
		"0000-01-01T00:00:00Z", "9999-12-31T23:59:59Z", "1970-01-01T00:00:00,7Z",
		"1970-01-01T00:00:00+24:00", "1970-01-01T00:00:00+00:60", "1970-01-01T00:00:60Z",
		"1970-01-01t00:00:00z", "1970-01-01T00:00:00.000000001Z", "1970-01-01T00:00:00.\xffZ"} {
		for end := 0; end <= len(raw); end++ {
			for mode := range 3 {
				for _, off := range []int{-3600, 0, 3600} {
					fixed = append(fixed, fixture{Raw: []byte(raw[:end]), Mode: mode, West: -off, East: off})
				}
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		rows := make([]fixture, 20000)
		for i := range rows {
			off := (rng.Intn(2879) - 1439) * 60
			when := time.Unix(rng.Int63n(120000000000)-60000000000, int64(rng.Intn(1000000000))).In(time.FixedZone("fixture", off))
			raw := when.AppendFormat(nil, time.RFC3339Nano)
			if i%3 == 0 && len(raw) > 0 {
				raw[rng.Intn(len(raw))] = byte(rng.Uint32())
			}
			if i%5 == 0 {
				raw = raw[:rng.Intn(len(raw)+1)]
			}
			rows[i] = fixture{Raw: raw, Mode: i % 3, West: off, East: -off}
		}
		compare(fmt.Sprint("seed ", seed), rows)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_RFC3339_DECODE", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanRFC3339Decode", "difftest/time/rfc3339-decode/testdata/export_test.go",
		"difftest/time/rfc3339-decode/testdata/decode_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
