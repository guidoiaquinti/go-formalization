package main

import (
	"fmt"
	"log"
	"math"
	"math/big"
	"math/rand/v2"
	"runtime"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input strings.Builder
	var wants []string
	var modulus big.Int
	modulus.Lsh(big.NewInt(1), 64)

	signedDifference := func(alloc, free int64) int64 {
		var left, right big.Int
		left.Sub(left.SetInt64(alloc), right.SetInt64(free))
		left.Mod(&left, &modulus)
		if left.Bit(63) == 1 {
			left.Sub(&left, &modulus)
		}
		return left.Int64()
	}
	add := func(record runtime.MemProfileRecord) error {
		wantBytes := signedDifference(record.AllocBytes, record.FreeBytes)
		wantObjects := signedDifference(record.AllocObjects, record.FreeObjects)
		original := record
		if gotBytes, gotObjects := record.InUseBytes(), record.InUseObjects(); gotBytes != wantBytes || gotObjects != wantObjects {
			return fmt.Errorf("case %+v: Go = (%d, %d), want (%d, %d)", original, gotBytes, gotObjects, wantBytes, wantObjects)
		}
		if record != original {
			return fmt.Errorf("case %+v: record changed", original)
		}

		fmt.Fprintf(&input, "%d %d %d %d\n", record.AllocBytes, record.FreeBytes, record.AllocObjects, record.FreeObjects)
		wants = append(wants, fmt.Sprintf("%d %d", wantBytes, wantObjects))
		return nil
	}

	edges := []int64{math.MinInt64, math.MinInt64 + 1, -2, -1, 0, 1, 2, math.MaxInt64 - 1, math.MaxInt64}
	for i, left := range edges {
		for j, right := range edges {
			record := runtime.MemProfileRecord{
				AllocBytes: left, FreeBytes: right,
				AllocObjects: edges[j], FreeObjects: edges[len(edges)-1-i],
				Stack0: [32]uintptr{1, 0, ^uintptr(0)},
			}
			if err := add(record); err != nil {
				return err
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			record := runtime.MemProfileRecord{
				AllocBytes: int64(rng.Uint64()), FreeBytes: int64(rng.Uint64()),
				AllocObjects: int64(rng.Uint64()), FreeObjects: int64(rng.Uint64()),
			}
			if err := add(record); err != nil {
				return err
			}
		}
	}
	for i, row := range check.LeanRows("godiff-runtime-mem-profile-in-use", len(wants), strings.NewReader(input.String())) {
		if row != wants[i] {
			return fmt.Errorf("case %d: Lean = %q, want %q", i, row, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d signed memory accounting records.\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
