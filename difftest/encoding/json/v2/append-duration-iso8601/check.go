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
	Prefix   string
	Want     string
}

// isoDuration spells the restricted grammar using absolute elapsed time.
func isoDuration(d int64) string {
	if d == 0 {
		return "PT0S"
	}
	var out strings.Builder
	if d < 0 {
		out.WriteByte('-')
	}
	out.WriteString("PT")
	ns := new(big.Int).Abs(big.NewInt(d)).Uint64()
	for _, unit := range []struct {
		ns    uint64
		label byte
	}{{3_600_000_000_000, 'H'}, {60_000_000_000, 'M'}} {
		if count := ns / unit.ns; count != 0 {
			out.WriteString(strconv.FormatUint(count, 10))
			out.WriteByte(unit.label)
		}
		ns %= unit.ns
	}
	if ns != 0 {
		ratio := new(big.Rat).SetFrac64(int64(ns), 1_000_000_000)
		out.WriteString(strings.TrimRight(strings.TrimRight(ratio.FloatString(9), "0"), "."))
		out.WriteByte('S')
	}
	return out.String()
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	add := func(d int64, prefix string) {
		rows = append(rows, fixture{d, prefix, prefix + isoDuration(d)})
		fmt.Fprint(&wire, d)
		for _, b := range []byte(prefix) {
			fmt.Fprint(&wire, " ", b)
		}
		fmt.Fprintln(&wire)
	}
	for _, d := range []int64{0, 1, 2, 999_999_999, 1_000_000_000, 1_000_000_001, 59_999_999_999, 60_000_000_000, 60_000_000_001, 3_599_999_999_999, 3_600_000_000_000, 3_600_000_000_001, math.MaxInt64} {
		for _, prefix := range []string{"", "0\xff", "prefix.0"} {
			add(d, prefix)
			if d != 0 {
				add(-d, prefix)
			}
		}
	}
	for _, prefix := range []string{"", "0\xff", "prefix.0"} {
		add(math.MinInt64, prefix)
	}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			d := int64(rng.Uint64())
			if i%3 == 0 {
				d = d / 100 * 100
			}
			prefix := make([]byte, rng.Intn(8))
			rng.Read(prefix)
			add(d, string(prefix))
		}
	}
	for i, got := range check.LeanRows("godiff-jsonv2-duration-iso8601", len(rows), &wire) {
		var want strings.Builder
		for j, b := range []byte(rows[i].Want) {
			if j > 0 {
				want.WriteByte(',')
			}
			want.WriteString(strconv.Itoa(int(b)))
		}
		if got != want.String() {
			return fmt.Errorf("row %d duration %d prefix %q: Lean %q, expected %q", i, rows[i].Duration, rows[i].Prefix, got, rows[i].Want)
		}
	}
	f, err := os.CreateTemp("", "golean-duration-iso8601-*")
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
	if err := os.Setenv("GOLEAN_DURATION_ISO8601", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanDurationISO8601", "difftest/encoding/json/v2/append-duration-iso8601/testdata/iso8601_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
