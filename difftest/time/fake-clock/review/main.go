package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Duration int64
	Want     string
}

func main() {
	const start = "946684800000000000,946684800,0,0,true"
	const near = "946684800999999998,946684800,999999998,0,true"
	const rollover = "946684801000000000,946684801,0,0,true"
	const step = "946684801000000001,946684801,1,0,true"
	cases := []struct {
		now, duration int64
		before, after string
	}{
		{946684800000000000, -7, start, start},
		{946684800000000000, 999999998, start, near},
		{946684800999999998, 0, near, near},
		{946684800999999998, 2, near, rollover},
		{946684801000000000, -1000000000, rollover, rollover},
		{946684801000000000, 1, rollover, step},
	}
	file, err := os.CreateTemp("", "synctest-fake-clock-review-*")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprintln(&input, c.now, c.duration)
		must(enc.Encode(fixture{c.duration, "false|" + c.before + "|" + c.after}))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_TIME_FAKE_CLOCK", file.Name()))
	must(check.TestInPackage("time", "TestGoLeanFakeClock", "difftest/time/fake-clock/testdata/export_test.go", "difftest/time/fake-clock/testdata/clock_test.go"))
	rows := check.LeanRows("godiff-time-fake-clock", len(cases), &input)
	for i, got := range rows {
		if want := "false|" + cases[i].before + "|" + cases[i].after; got != want {
			log.Fatalf("row %d: got %q want %q", i, got, want)
		}
	}
	for _, m := range []struct {
		row, col int
		wrong    string
	}{
		{0, 0, "true"}, {0, 2, "946684799999999993,946684799,999999993,0,true"},
		{1, 2, "946684800999999998,946684800,999999998,946684800999999998,true"},
		{2, 2, "946684800999999999,946684800,999999999,0,true"},
		{3, 2, "946684800999999998,946684801,0,0,true"},
		{3, 2, "946684801000000000,946684800,1000000000,0,true"},
		{5, 2, "946684801000000001,946684801,1,0,false"},
	} {
		if strings.Split(rows[m.row], "|")[m.col] == m.wrong {
			log.Fatalf("row %d column %d accepted mutant", m.row, m.col)
		}
	}
	fmt.Println("Six pinned Go and Lean fixtures reject seven incorrect deterministic clock observations.")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
