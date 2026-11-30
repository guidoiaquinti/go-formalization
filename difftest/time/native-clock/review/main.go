package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode  int
	Delay int64
	Want  string
}

func main() {
	rows := []struct {
		fixture
		wrong string
	}{
		{fixture{Mode: 0, Want: "real"}, "fake"},
		{fixture{Mode: 1, Delay: 1, Want: "real"}, "fake"},
		{fixture{Mode: 1, Delay: 1000000001, Want: "real"}, "fake"},
		{fixture{Mode: 1, Delay: 172800000000000, Want: "real"}, "outside-wall-window"},
		{fixture{Mode: 2, Want: "sigchld"}, "none"},
		{fixture{Mode: 2, Want: "sigchld"}, "none"},
	}
	f, err := os.CreateTemp("", "golean-time-native-clock-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, r := range rows {
		must(enc.Encode(r.fixture))
		fmt.Fprintln(&input, r.Mode, r.Delay)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_NATIVE_CLOCK", f.Name()))
	const base = "difftest/time/native-clock/testdata/"
	must(check.TestInPackage("time", "TestGoLeanNativeClock", base+"export_test.go", base+"clock_test.go"))
	for i, got := range check.LeanRows("godiff-time-native-clock", len(rows), &input) {
		r := rows[i]
		if got != r.Want || got == r.wrong {
			log.Fatalf("row %d got %q, want %q, reject %q", i, got, r.Want, r.wrong)
		}
	}
	fmt.Printf("%d pinned native clock controls rejected %d altered receipts\n", len(rows), len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
