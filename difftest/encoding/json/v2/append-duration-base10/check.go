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
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Duration int64
	Scale    uint64
	Prefix   string
	Want     string
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	powers := [20]uint64{1}
	for n := 1; n < len(powers); n++ {
		powers[n] = powers[n-1] * 10
	}
	add := func(d int64, width int, prefix string) {
		scale := powers[width]
		ratio := new(big.Rat).SetFrac(big.NewInt(d), new(big.Int).SetUint64(scale))
		fraction := ratio.FloatString(width)
		if width > 0 {
			fraction = strings.TrimRight(strings.TrimRight(fraction, "0"), ".")
		}
		rows = append(rows, fixture{d, scale, prefix, prefix + fraction})
		fmt.Fprint(&wire, d, " ", width)
		for _, b := range []byte(prefix) {
			fmt.Fprint(&wire, " ", b)
		}
		fmt.Fprintln(&wire)
	}
	for width := range powers {
		for _, d := range []int64{math.MinInt64, math.MinInt64 + 1, -1200, -1000, -999, -1, 0, 1, 999, 1000, 1200, math.MaxInt64 - 1, math.MaxInt64} {
			for _, prefix := range []string{"", "0\xff", "prefix.0"} {
				add(d, width, prefix)
			}
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			width := rng.Intn(len(powers))
			d := int64(rng.Uint64())
			if i%3 == 0 {
				d = d / 100 * 100
			}
			prefix := make([]byte, rng.Intn(8))
			rng.Read(prefix)
			add(d, width, string(prefix))
		}
	}
	for i, got := range check.LeanRows("godiff-jsonv2-duration-base10", len(rows), &wire) {
		var want strings.Builder
		for j, b := range []byte(rows[i].Want) {
			if j > 0 {
				want.WriteByte(',')
			}
			want.WriteString(strconv.Itoa(int(b)))
		}
		if got != want.String() {
			return fmt.Errorf("row %d duration %d scale %d prefix %q: Lean %q, expected %q", i, rows[i].Duration, rows[i].Scale, rows[i].Prefix, got, rows[i].Want)
		}
	}
	f, err := os.CreateTemp("", "golean-duration-base10-*")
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
	if err := os.Setenv("GOLEAN_DURATION_BASE10", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanDurationBase10", "difftest/encoding/json/v2/append-duration-base10/testdata/base10_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
