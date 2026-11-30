package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"os"
	"runtime"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Raw, Delta, Expected, Offset uint64
	Want                         string
}

func main() {
	const amdOffset uint64 = 0xffff800000000000
	const sign uint64 = 1 << 63
	rows := []struct {
		raw, delta, expected          uint64
		state, loadArm, loadAMD, mark string
		field                         int
		alternative                   string
	}{
		{0, 0, 0, "0 0 0 0", "0", "18446603336221196288", "false", 5, "true"},
		{5, 3, 9, "0 3 5 18446744073709551613", "5", "18446603336221196293", "false", 0, "5"},
		{4, 6, 4, "0 4 4 18446744073709551610", "4", "18446603336221196292", "false", 1, "6"},
		{math.MaxUint64, 7, 1, "18446744073709551615 18446744073709551615 7 18446744073709551609", "1", "18446603336221196289", "true", 2, "18446744073709551615"},
		{math.MaxUint64, 7, 2, "18446744073709551615 18446744073709551615 18446744073709551615 18446744073709551609", "1", "18446603336221196289", "true", 2, "7"},
		{7, math.MaxUint64, 1, "0 18446744073709551615 7 1", "7", "18446603336221196295", "false", 1, "7"},
		{sign, 9, sign, "9223372036854775808 9223372036854775808 9 18446744073709551607", "9223372036854775808", "9223231299366420480", "true", 0, "0"},
		{sign, 4, sign - 1, "9223372036854775808 9223372036854775808 9223372036854775808 18446744073709551612", "9223372036854775808", "9223231299366420480", "true", 3, "4"},
		{sign - 1, sign, 1, "0 9223372036854775808 9223372036854775807 9223372036854775808", "9223372036854775807", "9223231299366420479", "false", 4, "0"},
	}
	f, err := os.CreateTemp("", "golean-atomic-offaddr-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var wire bytes.Buffer
	var nativeOffset uint64
	if runtime.GOARCH == "amd64" {
		nativeOffset = amdOffset
	}
	var wants []string
	for _, offset := range []uint64{0, amdOffset} {
		for _, r := range rows {
			addr := r.loadArm
			if offset == amdOffset {
				addr = r.loadAMD
			}
			want := strings.Join([]string{r.state, addr, r.mark}, " ")
			wants = append(wants, want)
			if offset == nativeOffset {
				must(enc.Encode(fixture{r.raw, r.delta, r.expected, offset, want}))
			}
			fmt.Fprintln(&wire, offset, r.raw, r.delta, r.expected)
		}
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_ATOMIC_OFFADDR_REVIEW", f.Name()))
	const dir = "difftest/runtime/atomic-offaddr/"
	must(check.TestInPackage("runtime", "TestGoLeanAtomicOffAddrIndependent", dir+"testdata/export_test.go", dir+"review/testdata/atomic_test.go"))
	for i, got := range check.LeanRows("godiff-runtime-atomic-offaddr", len(wants), &wire) {
		r := rows[i%len(rows)]
		if got != wants[i] || strings.Fields(got)[r.field] == r.alternative {
			log.Fatalf("row %d: got %q, want %q, alternative field %d=%q", i, got, wants[i], r.field, r.alternative)
		}
	}
	log.Print("9 native and 18 Lean literal cases rejected 18 alternatives")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
