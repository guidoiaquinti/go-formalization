package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Phase, First, Replacement, Period, Argument, Channel int
	Want                                                 string
}

func main() {
	f, err := os.CreateTemp("", "golean-time-runtime-timers-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			fmt.Fprintln(&input, c.Phase, c.First, c.Replacement, c.Period, c.Argument, c.Channel)
		}
		for i, got := range check.LeanRows("godiff-time-runtime-timers", len(rows), &input) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lean rows\n", label, len(rows))
	}
	periods := []int{0, 2, 5, 11}
	var fixed []fixture
	for phase := range 3 {
		for _, first := range []int{1, 3, 15} {
			for _, replacement := range []int{1, 3, 15} {
				for _, period := range periods {
					for _, channel := range []int{0, 1, 2, 17} {
						fixed = append(fixed, fixture{phase, first, replacement, period, 177, channel, ""})
					}
				}
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				rows[i] = fixture{rng.Intn(3), 1 + rng.Intn(49), 1 + rng.Intn(49),
					periods[rng.Intn(len(periods))], rng.Intn(65536), rng.Intn(18), ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_RUNTIME_TIMERS", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanRuntimeTimers",
		"difftest/time/runtime-timers/testdata/export_test.go",
		"difftest/time/runtime-timers/testdata/timers_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
