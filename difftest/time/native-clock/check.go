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
	Mode  int
	Delay int64
	Want  string
}

func main() {
	f, err := os.CreateTemp("", "golean-time-native-clock-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			fmt.Fprintln(&input, c.Mode, c.Delay)
		}
		for i, want := range check.LeanRows("godiff-time-native-clock", len(rows), &input) {
			rows[i].Want = want
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lean rows\n", label, len(rows))
	}
	fixed := []fixture{{Mode: 0}}
	for _, delay := range []int64{0, 1, 999999999, 1000000000, 86400 * 1000000000} {
		fixed = append(fixed, fixture{Mode: 1, Delay: delay})
	}
	for range 16 {
		fixed = append(fixed, fixture{Mode: 2})
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				rows[i] = fixture{Mode: i % 2, Delay: rng.Int63n(48 * 60 * 60 * 1000000000)}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_NATIVE_CLOCK", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanNativeClock", "difftest/time/native-clock/testdata/export_test.go",
		"difftest/time/native-clock/testdata/clock_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
