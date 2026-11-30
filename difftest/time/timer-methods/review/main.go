package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Phase    int
	Duration int64
	Want     string
}

func main() {
	const epoch int64 = 946684800000000000
	cases := []struct {
		fixture
		now int64
	}{
		{fixture{2, 2, "true,idle|true,946684800000000006,idle|idle|946684800000000006,946684800000000008"}, epoch + 4},
		{fixture{4, -1, "false,idle|false,946684800000000003,idle|idle|panic:non-positive interval for Ticker.Reset"}, epoch + 3},
		{fixture{0, 0, "panic:time: Stop called on uninitialized Timer|panic:time: Reset called on uninitialized Timer|nil|panic:non-positive interval for Ticker.Reset"}, epoch},
		{fixture{3, 1, "false,idle|false,946684800000000001,idle|idle|946684800000000001,946684800000000002"}, epoch},
		{fixture{1, math.MinInt64, "true,idle|true,946684800000000000,idle|idle|panic:non-positive interval for Ticker.Reset"}, epoch},
	}
	var input bytes.Buffer
	file, err := os.CreateTemp("", "golean-timer-methods-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	encoder := gob.NewEncoder(file)
	for _, c := range cases {
		fmt.Fprintln(&input, c.Phase, c.now, c.Duration)
		must(encoder.Encode(c.fixture))
	}
	must(file.Close())
	results := check.LeanRows("godiff-time-timer-methods", len(cases), &input)
	for i, got := range results {
		if got != cases[i].Want {
			log.Fatalf("row %d: Lean got %q, want %q", i, got, cases[i].Want)
		}
	}
	mutations := []struct {
		row, column int
		alternative string
	}{
		{0, 0, "false,idle"},
		{0, 1, "true,946684800000000003,idle"},
		{1, 1, "true,946684800000000003,idle"},
		{0, 2, "closed"},
		{2, 2, "idle"},
		{2, 3, "panic:time: Reset called on uninitialized Ticker"},
		{3, 3, "946684800000000001,946684800000000004"},
	}
	for _, m := range mutations {
		if strings.Split(results[m.row], "|")[m.column] == m.alternative {
			log.Fatalf("row %d column %d accepted altered output %q", m.row, m.column, m.alternative)
		}
	}
	must(os.Setenv("GOLEAN_TIME_TIMER_METHODS", file.Name()))
	must(check.TestInPackage("time", "TestGoLeanTimerMethods", "difftest/time/timer-methods/testdata/methods_test.go"))
	fmt.Printf("Time timer methods: %d pinned Go and Lean fixtures rejected %d altered observations\n", len(cases), len(mutations))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
