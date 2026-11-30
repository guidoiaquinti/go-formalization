package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Duration int64
	Want     string
}

func main() {
	f, err := os.CreateTemp("", "golean-fake-clock-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	now := int64(946684800000000000)
	compare := func(label string, rows []int64) {
		var input bytes.Buffer
		var wants []string
		observe := func(n int64) string { return fmt.Sprintf("%d,%d,%d,0,true", n, n/1000000000, n%1000000000) }
		for _, d := range rows {
			fmt.Fprintln(&input, now, d)
			before := observe(now)
			if d > 0 {
				now += d
			}
			wants = append(wants, "false|"+before+"|"+observe(now))
		}
		for i, got := range check.LeanRows("godiff-time-fake-clock", len(rows), &input) {
			if got != wants[i] {
				log.Fatalf("%s row %d: oracle %q, Lean %q", label, i, wants[i], got)
			}
			must(enc.Encode(fixture{rows[i], got}))
		}
		fmt.Printf("fake clock %s: %d rows\n", label, len(rows))
	}
	compare("fixed", []int64{math.MinInt64, -1000000001, -1, 0, 999999999, 0, 1, -1, 1, 999999999, 1000000000, 86400000000000})
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]int64, 5000)
			for i := range rows {
				rows[i] = rng.Int63n(10000000001) - 5000000000
				if i%17 == 0 {
					rows[i] = 0
				}
			}
			compare(fmt.Sprintf("%d/%d", seed, block), rows)
		}
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_FAKE_CLOCK", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanFakeClock", "difftest/time/fake-clock/testdata/export_test.go", "difftest/time/fake-clock/testdata/clock_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
