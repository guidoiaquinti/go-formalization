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
	Advance, Duration, Delta int64
	Wall, Ext                uint64
	Mode                     int
	Want                     string
}

func main() {
	const internal = 63082281600
	const initialNanos = 946684800000000000
	const packed = 1<<63 | 3628972800<<30 | 2
	rows := []fixture{
		{0, math.MaxInt64, 0, 0, internal, 2, "0,63082281600,2|0|0|9223372036854775807|full"},
		{17, -5, 5, 3, internal, 1, "17,63082281600,2|14|-14|946684800000000017|12,63082281600,2"},
		{1, 1, 0, 0, 0, 0, "18,63082281600,2|9223372036854775807|-9223372036854775808|946684800000000019|nil"},
		{0, 0, 1, 0, internal + 10000000000, 2, "18,63082281600,2|-9223372036854775808|9223372036854775807|946684800000000018|full"},
		{0, 0, 20, packed, math.MaxInt64, 1, "18,63082281600,2|16|-16|946684800000000018|999999998,63082281599,2"},
	}
	f, err := os.CreateTemp("", "golean-clock-runtime-review-")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	nano := int64(initialNanos)
	for _, c := range rows {
		must(enc.Encode(c))
		nano += c.Advance
		fmt.Fprintln(&input, nano, c.Wall, c.Ext, c.Duration, c.Delta, c.Mode)
	}
	must(f.Close())
	got := check.LeanRows("godiff-time-clock-runtime", len(rows), &input)
	for i, actual := range got {
		if actual != rows[i].Want {
			log.Fatalf("row %d got %q expected %q", i, actual, rows[i].Want)
		}
	}
	mutants := []struct {
		row, field int
		wrong      string
	}{
		{0, 0, "0,63082281600,0"},
		{2, 1, "-9223372036854775808"},
		{3, 2, "-9223372036854775808"},
		{0, 3, "-8276687236854775809"},
		{1, 3, "946684800000000012"},
		{0, 4, "0,63082281600,2"},
		{4, 4, "38,63082281600,2"},
	}
	for i, m := range mutants {
		if strings.Split(got[m.row], "|")[m.field] == m.wrong {
			log.Fatalf("accepted mutant %d", i)
		}
	}
	must(os.Setenv("GOLEAN_TIME_CLOCK_RUNTIME", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanClockRuntime", "difftest/time/clock-runtime/testdata/export_test.go", "difftest/time/clock-runtime/testdata/clock_test.go"))
	fmt.Printf("clock runtime review: %d pinned Go/Lean observations and %d mutants rejected\n", len(rows), len(mutants))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
