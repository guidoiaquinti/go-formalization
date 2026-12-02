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
	Input, Expected string
	Scale           uint64
}

func expected(input string, scale uint64) string {
	negative := strings.HasPrefix(input, "-")
	text := strings.TrimPrefix(input, "-")
	whole, fraction, hasPoint := strings.Cut(text, ".")
	digits := func(s string) bool {
		return s != "" && strings.IndexFunc(s, func(r rune) bool { return r < '0' || r > '9' }) < 0
	}
	if !digits(whole) || (len(whole) > 1 && whole[0] == '0') || (hasPoint && !digits(fraction)) {
		return "syntax"
	}
	numerator, _ := new(big.Int).SetString(whole+fraction, 10)
	numerator.Mul(numerator, big.NewInt(int64(1000000000/scale)))
	denominator := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(len(fraction))), nil)
	nanos := numerator.Quo(numerator, denominator)
	if negative {
		if nanos.Sign() == 0 {
			return "range"
		}
		nanos.Neg(nanos)
	}
	second, nano := new(big.Int), new(big.Int)
	second.DivMod(nanos, big.NewInt(1000000000), nano)
	if !second.IsInt64() {
		return "range"
	}
	return second.String() + ":" + nano.String()
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	scales := []uint64{1, 1000, 1000000, 1000000000}
	add := func(input string, mode int) {
		scale := scales[mode]
		rows = append(rows, fixture{input, expected(input, scale), scale})
		fmt.Fprint(&wire, mode*3)
		for _, b := range []byte(input) {
			fmt.Fprint(&wire, " ", b)
		}
		fmt.Fprintln(&wire)
	}
	format := func(sec, nsec int64, mode int) string {
		numerator := new(big.Int).Mul(big.NewInt(sec), big.NewInt(1000000000))
		numerator.Add(numerator, big.NewInt(nsec))
		return new(big.Rat).SetFrac(numerator, big.NewInt(int64(1000000000/scales[mode]))).FloatString(9 - mode*3)
	}
	for mode := range scales {
		for _, input := range []string{"", "-", "+1", "01", ".5", "1.", "1e2", "1.2.3", "-0", "-0.00000000001",
			"0", "-0.5", "0.123456789987", "18446744073709551615", "18446744073709551616"} {
			add(input, mode)
		}
		for _, sec := range []int64{math.MinInt64, math.MinInt64 + 1, -1, 0, 1, math.MaxInt64 - 1, math.MaxInt64} {
			for _, nano := range []int64{0, 1, 999999999} {
				add(format(sec, nano, mode), mode)
			}
		}
		add(new(big.Int).Mul(new(big.Int).Lsh(big.NewInt(1), 63), big.NewInt(int64(scales[mode]))).String(), mode)
	}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for i := range 20000 {
			sec := int64(rng.Uint64())
			if i%2 == 0 {
				sec %= 1000000001
			}
			mode := rng.Intn(len(scales))
			add(format(sec, rng.Int63n(1000000000), mode), mode)
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-parse-time-unix", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-parse-time-unix-*")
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
	if err := os.Setenv("GOLEAN_PARSE_TIME_UNIX", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanParseTimeUnix", "difftest/encoding/json/v2/parse-time-unix/testdata/parse_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
