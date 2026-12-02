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
	Input, Expected string
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	add := func(input string, nanos int64, status string) {
		rows = append(rows, fixture{input, fmt.Sprintf("%d:%s", nanos, status)})
		for _, b := range []byte(input) {
			fmt.Fprintf(&wire, "%d ", b)
		}
		fmt.Fprintln(&wire)
	}
	for _, input := range []string{"P", "PT", "1S", "PT.5S", "PT1.S", "PT1.5H1M", "P1.5D", "PT1S1M", "PT1.0xS", "PT1S1S", "P1DT", "PT18446744073709551616S!"} {
		add(input, 0, "syntax")
	}
	for _, input := range []string{"PT9223372036.854775808S", "-PT9223372036.854775809S", "PT18446744073709551616S", "PT5124096H30M"} {
		add(input, 0, "range")
	}
	add("PT9223372036.854775807S", math.MaxInt64, "ok")
	add("-PT9223372036.854775808S", math.MinInt64, "ok")
	add("-PT0S", 0, "ok")
	add("+pt0001,25s", 1250000000, "ok")
	add("PT0.123456789987S", 123456789, "ok")
	add("PT1.5H", 5400000000000, "ok")
	add("PT1.25M", 75000000000, "ok")
	add("PT0.000000000025M", 2, "ok")
	add("P1Y1M1W1DT2H", 34885098000000000, "inaccurate")
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 20000 {
			nanos := int64(rng.Uint64())
			magnitude := uint64(nanos)
			sign := ""
			if nanos < 0 {
				magnitude = -magnitude
				sign = "-"
			}
			seconds, fraction := magnitude/1000000000, magnitude%1000000000
			text := fmt.Sprintf("%sPT%dH%dM%d.%09dS", sign, seconds/3600, seconds/60%60, seconds%60, fraction)
			if rng.Intn(2) == 0 {
				text = strings.ToLower(strings.Replace(text, ".", ",", 1))
			}
			add(text, nanos, "ok")
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-parse-duration-iso8601", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-parse-duration-iso8601-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = gob.NewEncoder(f).Encode(rows)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_PARSE_DURATION_ISO8601", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanParseDurationISO8601", "difftest/encoding/json/v2/parse-duration-iso8601/testdata/parse_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
