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
	Sec, Nsec    int64
	Scale        uint64
	Prefix, Want string
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	scales := []uint64{1, 1000, 1000000, 1000000000}
	add := func(sec, nsec int64, mode int, prefix string) {
		scale := scales[mode]
		// Form the exact scaled timestamp as a single rational, without int64 overflow.
		numerator := new(big.Int).Mul(big.NewInt(sec), big.NewInt(1000000000))
		numerator.Add(numerator, big.NewInt(nsec))
		ratio := new(big.Rat).SetFrac(numerator, big.NewInt(int64(1000000000/scale)))
		precision := 9 - mode*3
		value := ratio.FloatString(precision)
		if precision > 0 {
			value = strings.TrimRight(strings.TrimRight(value, "0"), ".")
		}
		rows = append(rows, fixture{sec, nsec, scale, prefix, prefix + value})
		fmt.Fprint(&wire, sec, " ", nsec, " ", mode*3)
		for _, b := range []byte(prefix) {
			fmt.Fprint(&wire, " ", b)
		}
		fmt.Fprintln(&wire)
	}
	for mode := range scales {
		for _, sec := range []int64{math.MinInt64, -1000000001, -1000000000, -999999999, -1, 0, 1, 999999999, 1000000000, 1000000001, math.MaxInt64} {
			for _, nsec := range []int64{0, 1, 999, 1000, 999999999} {
				add(sec, nsec, mode, "p\xff")
			}
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for i := range 20000 {
			sec := int64(rng.Uint64())
			if i%2 == 0 {
				sec = sec % 1000000001
			}
			prefix := make([]byte, rng.Intn(8))
			rng.Read(prefix)
			add(sec, rng.Int63n(1000000000), rng.Intn(len(scales)), string(prefix))
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-append-time-unix", len(rows), &wire) {
		var want strings.Builder
		for j, b := range []byte(rows[i].Want) {
			if j > 0 {
				want.WriteByte(',')
			}
			want.WriteString(strconv.Itoa(int(b)))
		}
		if got != want.String() {
			return fmt.Errorf("row %d seconds %d prefix %q: Lean %q, expected %q", i, rows[i].Sec, rows[i].Prefix, got, rows[i].Want)
		}
	}
	f, err := os.CreateTemp("", "golean-append-time-unix-*")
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
	if err := os.Setenv("GOLEAN_APPEND_TIME_UNIX", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanAppendTimeUnix", "difftest/encoding/json/v2/append-time-unix/testdata/append_time_unix_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
