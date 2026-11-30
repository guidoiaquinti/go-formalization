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
	"time"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Duration time.Duration
	Delay    time.Duration
	Want     string
}

func main() {
	file, err := os.CreateTemp("", "golean-time-timer-constructors-*.gob")
	must(err)
	defer os.Remove(file.Name())
	encoder := gob.NewEncoder(file)
	var fixed []fixture
	for _, duration := range []time.Duration{math.MinInt64, -time.Second, -1, 0, 1, 2, 999, 1000, time.Second - 1, time.Second, time.Second + 1} {
		for _, delay := range []time.Duration{0, 1, time.Second + 2} {
			fixed = append(fixed, fixture{Duration: duration, Delay: delay})
		}
	}
	compare("boundaries", fixed, encoder)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		cases := make([]fixture, 20_000)
		for i := range cases {
			duration := time.Duration(rng.Int63n(2_000_000_003) - 1_000_000_001)
			var late time.Duration
			if i%3 == 0 {
				late = max(0, duration) + time.Duration(rng.Int63n(1_000_000_000))
			}
			cases[i] = fixture{Duration: duration, Delay: late}
		}
		compare(fmt.Sprintf("seed=%d", seed), cases, encoder)
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_TIME_TIMER_CONSTRUCTORS", file.Name()))
	must(check.TestInPackage("time", "TestGoLeanTimerConstructors", "difftest/time/timer-constructors/testdata/constructors_test.go"))
}

func compare(label string, cases []fixture, encoder *gob.Encoder) {
	const now = int64(946684800000000000)
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprintln(&input, now, int64(c.Duration))
	}
	rows := check.LeanRows("godiff-time-timer-constructors", len(cases), &input)
	for i, c := range cases {
		first := now + int64(max(0, c.Duration))
		timer := fmt.Sprintf("0:%d", first)
		ticker, tick := "panic", "nil"
		if c.Duration > 0 {
			ticker = fmt.Sprintf("0:%d,%d", first, first+int64(c.Duration))
			tick = ticker
		}
		want := strings.Join([]string{timer, timer, ticker, tick}, "|")
		if rows[i] != want {
			log.Fatalf("%s row %d (%+v): Lean %q, arithmetic oracle %q", label, i, c, rows[i], want)
		}
		c.Want = want
		must(encoder.Encode(c))
	}
	fmt.Printf("%s: %d Lean timer constructor rows agree with the arithmetic oracle\n", label, len(cases))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
