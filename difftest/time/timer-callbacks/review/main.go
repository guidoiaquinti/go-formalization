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
	Duration int64
	Cancel   bool
	Tag      int
	Seq      uint64
	Delta    int64
	Want     string
}

func main() {
	const epoch = 946684800000000000
	cases := []fixture{
		{math.MinInt64, true, 0, math.MaxUint64, math.MinInt64, "false,946684800000000000,idle|spawn"},
		{5, false, 0, 0, math.MaxInt64, "false,946684800000000005,idle|spawn"},
		{5, true, 2, 0, 0, "false,stopped,idle|assert"},
		{0, false, 1, 1, 0, "false,946684800000000000,idle|assert"},
		{3, false, 3, math.MaxUint64, 17, "false,946684800000000003,idle|assert"},
	}
	var input bytes.Buffer
	file, err := os.CreateTemp("", "golean-timer-callbacks-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	encoder := gob.NewEncoder(file)
	for _, c := range cases {
		cancel := 0
		if c.Cancel {
			cancel = 1
		}
		fmt.Fprintln(&input, epoch, c.Duration, cancel, c.Tag, c.Seq, c.Delta)
		must(encoder.Encode(c))
	}
	must(file.Close())
	rows := check.LeanRows("godiff-time-timer-callbacks", len(cases), &input)
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d: Lean got %q, want %q", i, got, cases[i].Want)
		}
	}
	mutations := []struct {
		row, field int
		wrong      string
	}{
		{0, 0, "false,stopped,idle"},
		{1, 0, "true,946684800000000005,idle"},
		{1, 0, "false,946684800000000005,946684800000000010"},
		{2, 0, "false,946684800000000005,idle"},
		{0, 1, "assert"},
		{2, 1, "spawn"},
		{3, 1, "spawn"},
		{4, 1, "spawn"},
	}
	for _, m := range mutations {
		if strings.Split(rows[m.row], "|")[m.field] == m.wrong {
			log.Fatalf("row %d field %d accepted altered output %q", m.row, m.field, m.wrong)
		}
	}
	must(os.Setenv("GOLEAN_TIME_TIMER_CALLBACKS", file.Name()))
	const dir = "difftest/time/timer-callbacks/testdata/"
	must(check.TestInPackage("time", "TestGoLeanTimerCallbacks", dir+"bridge_test.go", dir+"callbacks_test.go"))
	fmt.Printf("Timer callbacks: %d fixed Go and Lean fixtures rejected %d altered outputs\n", len(cases), len(mutations))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
