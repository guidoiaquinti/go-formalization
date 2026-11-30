package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/rand"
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
	file, err := os.CreateTemp("", "golean-time-timer-methods-*.gob")
	must(err)
	defer os.Remove(file.Name())
	encoder := gob.NewEncoder(file)
	var fixed []fixture
	for phase := range 5 {
		for _, duration := range []int64{math.MinInt64, -1_000_000_000, -1, 0, 1, 2, 3, 4, 999_999_999, 1_000_000_000} {
			fixed = append(fixed, fixture{Phase: phase, Duration: duration})
		}
	}
	compare("boundaries", fixed, encoder)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		rows := make([]fixture, 20_000)
		for i := range rows {
			rows[i] = fixture{Phase: rng.Intn(5), Duration: rng.Int63n(2_000_000_001) - 1_000_000_000}
		}
		compare(fmt.Sprintf("seed=%d", seed), rows, encoder)
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_TIME_TIMER_METHODS", file.Name()))
	must(check.TestInPackage("time", "TestGoLeanTimerMethods", "difftest/time/timer-methods/testdata/methods_test.go"))
}

func compare(label string, cases []fixture, encoder *gob.Encoder) {
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprintln(&input, c.Phase, c.at(), c.Duration)
	}
	rows := check.LeanRows("godiff-time-timer-methods", len(cases), &input)
	for i, c := range cases {
		at := c.at()
		active := c.Phase == 1 || c.Phase == 2
		stop := fmt.Sprintf("%t,idle", active)
		reset := fmt.Sprintf("%t,%d,idle", active, at+max(0, c.Duration))
		stopTick := "idle"
		resetTick := fmt.Sprintf("%d,%d", at+c.Duration, at+2*c.Duration)
		if c.Phase == 0 {
			stop, reset, stopTick, resetTick = "panic:time: Stop called on uninitialized Timer",
				"panic:time: Reset called on uninitialized Timer", "nil", "panic:time: Reset called on uninitialized Ticker"
		}
		if c.Duration <= 0 {
			resetTick = "panic:non-positive interval for Ticker.Reset"
		}
		c.Want = strings.Join([]string{stop, reset, stopTick, resetTick}, "|")
		if rows[i] != c.Want {
			log.Fatalf("%s row %d (%+v): Lean %q, arithmetic oracle %q", label, i, c, rows[i], c.Want)
		}
		must(encoder.Encode(c))
	}
	fmt.Printf("%s: %d Lean timer method rows agree with the arithmetic oracle\n", label, len(cases))
}

func (c fixture) at() int64 {
	const now = 946684800000000000
	const oldInterval = 3
	switch c.Phase {
	case 2:
		return now + oldInterval + 1
	case 4:
		return now + oldInterval
	default:
		return now
	}
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
