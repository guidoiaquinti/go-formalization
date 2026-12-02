package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/big"
	"math/rand"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Input, Status string
	Base          uint64
	Want          int64
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	bases := []uint64{1, 1000, 1000000, 1000000000}
	add := func(input string, mode int, value int64, status string) {
		rows = append(rows, fixture{input, status, bases[mode], value})
		fmt.Fprint(&wire, mode*3)
		for _, b := range []byte(input) {
			fmt.Fprint(&wire, " ", b)
		}
		fmt.Fprintln(&wire)
	}
	valid := func(value int64, mode int) {
		width := mode * 3
		decimal := new(big.Rat).SetFrac64(value, int64(bases[mode])).FloatString(width)
		if width > 0 {
			decimal = strings.TrimRight(strings.TrimRight(decimal, "0"), ".")
		}
		add(decimal, mode, value, "ok")
	}
	for mode := range bases {
		for _, value := range []int64{math.MinInt64, math.MaxInt64, -1, 0, 1, 999, 1000} {
			valid(value, mode)
		}
		for _, raw := range []string{"", "-", "+1", "00", "1.", "1e3", "18446744073709551616.x"} {
			add(raw, mode, 0, "syntax")
		}
		for _, raw := range []string{"-0", "18446744073709551616"} {
			add(raw, mode, 0, "range")
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 20000 {
			valid(int64(rng.Uint64()), rng.Intn(len(bases)))
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-parse-duration-base10", len(rows), &wire) {
		row := rows[i]
		if want := fmt.Sprintf("%d %s", row.Want, row.Status); got != want {
			return fmt.Errorf("row %d %+v: Lean %q, want %q", i, row, got, want)
		}
	}
	f, err := os.CreateTemp("", "golean-parse-duration-base10-*")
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
	if err := os.Setenv("GOLEAN_PARSE_DURATION_BASE10", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanParseDurationBase10", "difftest/encoding/json/v2/parse-duration-base10/testdata/parse_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
