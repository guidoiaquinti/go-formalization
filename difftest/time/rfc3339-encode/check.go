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
	"time"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Wall, Ext      uint64
	Offset, Length int
	UTC, Nano      bool
	Back           []byte
	Want           string
}

func flag(b bool) int {
	if b {
		return 1
	}
	return 0
}

func main() {
	f, err := os.CreateTemp("", "golean-time-rfc3339-*")
	must(err)
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			fmt.Fprint(&input, strconv.IntSize, " ", c.Wall, " ", c.Ext, " ", c.Offset, " ", flag(c.UTC), " ", flag(c.Nano), " ", c.Length)
			for _, b := range c.Back {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-time-rfc3339-encode", len(rows), &input) {
			c := rows[i]
			c.Want = got
			must(enc.Encode(c))
		}
		fmt.Printf("%s: %d Lean rows recorded\n", label, len(rows))
	}
	var fixed []fixture
	for _, year := range []int{-10000, -1, 0, 1, 1970, 2000, 9999, 10000, 10001} {
		for _, offset := range []int{math.MinInt, -86401, -86400, -86399, -60, -1, 0, 1, 59, 60, 86399, 86400, 86401, math.MaxInt} {
			for i, ns := range []uint64{0, 1, 10, 100000000, 999999999} {
				for _, cap := range []int{0, 1, 4, 17, 24, 35, 55} {
					ext := uint64(time.Date(year, 1, 2, 3, 4, 5, 0, time.UTC).Unix()) + 62135596800
					fixed = append(fixed, fixture{Wall: ns, Ext: ext, Offset: offset, Length: i % (cap + 1), Nano: i%2 == 0, Back: bytes.Repeat([]byte{0xa5}, cap)})
				}
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		rows := make([]fixture, 20000)
		for i := range rows {
			wall := rng.Uint64()&^uint64(1<<30-1) | uint64(rng.Intn(1000000000))
			ext := rng.Uint64()
			if i%2 == 0 {
				wall &= 1<<30 - 1
				ext = 62135596800 + uint64(rng.Int63n(500000000000)-250000000000)
			}
			offset := int(rng.Uint64())
			if i%3 == 0 {
				offset = rng.Intn(172803) - 86401
			}
			b := make([]byte, rng.Intn(55))
			rng.Read(b)
			rows[i] = fixture{Wall: wall, Ext: ext, Offset: offset, Length: rng.Intn(len(b) + 1), UTC: i%7 == 0, Nano: i%2 == 0, Back: b}
		}
		compare(fmt.Sprint("seed ", seed), rows)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_RFC3339_ENCODE", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanRFC3339Encode", "difftest/time/rfc3339-encode/testdata/export_test.go",
		"difftest/time/rfc3339-encode/testdata/encode_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
