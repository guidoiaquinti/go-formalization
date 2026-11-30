package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"os"
	"strings"
	"time"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Duration, Delay time.Duration
	Want            string
}

func main() {
	const epoch = int64(946684800000000000)
	cases := []fixture{
		{math.MinInt64, 7, "0:946684800000000000|0:946684800000000000|panic|nil"},
		{0, 0, "0:946684800000000000|0:946684800000000000|panic|nil"},
		{1, 9, "0:946684800000000001|0:946684800000000001|0:946684800000000001,946684800000000002|0:946684800000000001,946684800000000002"},
		{4, 2, "0:946684800000000004|0:946684800000000004|0:946684800000000004,946684800000000008|0:946684800000000004,946684800000000008"},
		{time.Hour, 0, "0:946688400000000000|0:946688400000000000|0:946688400000000000,946692000000000000|0:946688400000000000,946692000000000000"},
	}
	var input bytes.Buffer
	file, err := os.CreateTemp("", "golean-timer-constructors-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	encoder := gob.NewEncoder(file)
	for _, c := range cases {
		fmt.Fprintln(&input, epoch, c.Duration.Nanoseconds())
		must(encoder.Encode(c))
	}
	must(file.Close())
	results := check.LeanRows("godiff-time-timer-constructors", len(cases), &input)
	for i, got := range results {
		if got != cases[i].Want {
			log.Fatalf("row %d: Lean got %q, want %q", i, got, cases[i].Want)
		}
	}
	mutations := []struct {
		row, column int
		alternative string
	}{
		{2, 0, "1:946684800000000001"},
		{2, 1, "0:946684800000000009"},
		{1, 2, "nil"},
		{3, 2, "0:946684800000000004,946684800000000005"},
		{0, 3, "panic"},
		{3, 3, "0:946684800000000004"},
	}
	for _, m := range mutations {
		if strings.Split(results[m.row], "|")[m.column] == m.alternative {
			log.Fatalf("row %d column %d accepted altered output %q", m.row, m.column, m.alternative)
		}
	}
	must(os.Setenv("GOLEAN_TIME_TIMER_CONSTRUCTORS", file.Name()))
	must(check.TestInPackage("time", "TestGoLeanTimerConstructors",
		"difftest/time/timer-constructors/testdata/constructors_test.go"))
	fmt.Printf("Time constructors: %d pinned Go and Lean fixtures rejected %d altered outputs\n", len(cases), len(mutations))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
