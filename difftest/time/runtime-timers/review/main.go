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
	Phase, First, Replacement, Period, Argument, Channel int
	Want                                                 string
}

func main() {
	cases := []fixture{
		{0, 4, 3, 5, 9, 1, "1|4:9:0:0;9:9:0:0|true:false|true:3:9:0:0;8:9:0:0"},
		{1, 3, 5, 0, 22, 0, "0|3:22:0:0|false:false|false:8:22:0:0"},
		{2, 4, 3, 5, 7, 17, "17|4:7:0:0;9:7:0:0|false:false|false:3:7:0:0;8:7:0:0"},
	}
	mutations := []struct {
		name           string
		fixture, field int
		altered        string
	}{
		{"syncTimer drops a nonnil channel pointer", 0, 0, "0"},
		{"newTimer loses the periodic callback", 0, 1, "4:9:0:0"},
		{"stopTimer reports true after expiration", 1, 2, "true:false"},
		{"stopTimer reports true for the second stop", 0, 2, "true:true"},
		{"resetTimer ignores elapsed time after expiry", 1, 3, "false:5:22:0:0"},
		{"resetTimer delivers the old schedule as well", 0, 3, "true:3:9:0:0;4:9:0:0;8:9:0:0"},
		{"resetTimer reports true for an already stopped timer", 2, 3, "true:3:7:0:0;8:7:0:0"},
	}
	file, err := os.CreateTemp("", "go-lean-runtime-timers-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprintln(&input, c.Phase, c.First, c.Replacement, c.Period, c.Argument, c.Channel)
		must(enc.Encode(c))
	}
	must(file.Close())
	rows := check.LeanRows("godiff-time-runtime-timers", len(cases), &input)
	for i, row := range rows {
		if row != cases[i].Want {
			log.Fatalf("fixture %d: got %q, want %q", i, row, cases[i].Want)
		}
	}
	must(os.Setenv("GOLEAN_TIME_RUNTIME_TIMERS", file.Name()))
	must(check.TestInPackage("time", "TestGoLeanRuntimeTimers",
		"difftest/time/runtime-timers/testdata/export_test.go",
		"difftest/time/runtime-timers/testdata/timers_test.go"))
	for _, m := range mutations {
		parts := strings.Split(rows[m.fixture], "|")
		parts[m.field] = m.altered
		if strings.Join(parts, "|") == cases[m.fixture].Want {
			log.Fatalf("mutation survived: %s", m.name)
		}
	}
	fmt.Printf("passed %d fixture comparisons and rejected %d altered observations\n", len(cases), len(mutations))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
