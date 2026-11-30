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
	Cancel   bool
	Tag      int
	Seq      uint64
	Delta    int64
	Want     string
}

func main() {
	file, err := os.CreateTemp("", "golean-time-timer-callbacks-*.gob")
	must(err)
	defer os.Remove(file.Name())
	encoder := gob.NewEncoder(file)
	var fixed []fixture
	for _, d := range []int64{math.MinInt64, -1_000_000_000, -1, 0, 1, 2, 999_999_999, 1_000_000_000} {
		for tag := range 4 {
			for _, cancel := range []bool{false, true} {
				fixed = append(fixed, fixture{Duration: d, Cancel: cancel, Tag: tag, Seq: math.MaxUint64, Delta: math.MinInt64})
			}
		}
	}
	compare("boundaries", fixed, encoder)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		rows := make([]fixture, 20_000)
		for i := range rows {
			rows[i] = fixture{
				Duration: rng.Int63n(2_000_000_001) - 1_000_000_000,
				Cancel:   rng.Intn(2) == 1, Tag: rng.Intn(4),
				Seq: rng.Uint64(), Delta: int64(rng.Uint64()),
			}
		}
		compare(fmt.Sprintf("seed=%d", seed), rows, encoder)
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_TIME_TIMER_CALLBACKS", file.Name()))
	const dir = "difftest/time/timer-callbacks/testdata/"
	must(check.TestInPackage("time", "TestGoLeanTimerCallbacks", dir+"bridge_test.go", dir+"callbacks_test.go"))
}

func compare(label string, rows []fixture, encoder *gob.Encoder) {
	const now = 946684800000000000
	var input bytes.Buffer
	for _, c := range rows {
		cancel := 0
		if c.Cancel {
			cancel = 1
		}
		fmt.Fprintln(&input, now, c.Duration, cancel, c.Tag, c.Seq, c.Delta)
	}
	got := check.LeanRows("godiff-time-timer-callbacks", len(rows), &input)
	for i, c := range rows {
		after := fmt.Sprintf("%d", now+max(0, c.Duration))
		if c.Cancel && c.Duration > 0 {
			after = "stopped"
		}
		callback := "assert"
		if c.Tag == 0 {
			callback = "spawn"
		}
		c.Want = "false," + after + ",idle|" + callback
		if got[i] != c.Want {
			log.Fatalf("%s row %d (%+v): Lean %q, oracle %q", label, i, c, got[i], c.Want)
		}
		must(encoder.Encode(c))
	}
	fmt.Printf("%s: %d Lean timer callback rows match the arithmetic oracle\n", label, len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
