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
	Name   []byte
	Offset int
	Want   string
}

func main() {
	f, err := os.CreateTemp("", "golean-time-fixed-zone-*")
	must(err)
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			fmt.Fprint(&input, strconv.IntSize, " ", c.Offset)
			for _, b := range c.Name {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-time-fixed-zone", len(rows), &input) {
			c := rows[i]
			c.Want = got
			must(enc.Encode(c))
		}
		fmt.Printf("%s: %d Lean rows recorded\n", label, len(rows))
	}
	var fixed []fixture
	for _, name := range []string{"", "UTC", "x\xff\x00"} {
		for hour := -16; hour <= 18; hour++ {
			for _, part := range []int{-61, -60, -1, 0, 1, 60, 61} {
				fixed = append(fixed, fixture{Name: []byte(name), Offset: hour*3600 + part})
			}
		}
		fixed = append(fixed, fixture{Name: []byte(name), Offset: math.MinInt}, fixture{Name: []byte(name), Offset: math.MaxInt})
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		rows := make([]fixture, 20000)
		for i := range rows {
			raw := make([]byte, rng.Intn(16))
			rng.Read(raw)
			off := int(rng.Uint64())
			if i%2 == 0 {
				raw = nil
				off = (rng.Intn(41) - 20) * 3600
			}
			rows[i] = fixture{Name: raw, Offset: off}
		}
		compare(fmt.Sprint("seed ", seed), rows)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_FIXED_ZONE", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanFixedZone", "difftest/time/fixed-zone/testdata/export_test.go",
		"difftest/time/fixed-zone/testdata/fixed_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
