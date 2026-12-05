package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/big"
	"math/rand/v2"
	"os"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Size, Alloc, Free, Count, Cycles int64
	Stack                            []uintptr
	Alias                            bool
	Want                             string
}

func slotText(dst *strings.Builder, slots []uintptr, leadingSpace bool) {
	var digits [20]byte
	for i, v := range slots {
		if i > 0 || leadingSpace {
			dst.WriteByte(' ')
		}
		dst.Write(strconv.AppendUint(digits[:0], uint64(v), 10))
	}
}

func run() error {
	vectors, err := os.CreateTemp("", "golean-runtime-profile-copy-")
	if err != nil {
		return err
	}
	defer os.Remove(vectors.Name())
	defer vectors.Close()
	enc := json.NewEncoder(vectors)

	var modulus big.Int
	modulus.Lsh(big.NewInt(1), 64)
	mul := func(a, b int64) int64 {
		var left, right big.Int
		left.SetInt64(a)
		right.SetInt64(b)
		left.Mul(&left, &right)
		left.Mod(&left, &modulus)
		if left.Bit(63) == 1 {
			left.Sub(&left, &modulus)
		}
		return left.Int64()
	}
	var input strings.Builder
	var wants []string
	add := func(f fixture) error {
		var slots [32]uintptr
		for i := range slots {
			if i < len(f.Stack) {
				slots[i] = f.Stack[i]
			}
		}
		var expected strings.Builder
		slotText(&expected, slots[:], false)
		f.Want = fmt.Sprintf("%d %d %d %d|%d %d|%s|%s",
			mul(f.Alloc, f.Size), mul(f.Free, f.Size), f.Alloc, f.Free, f.Count, f.Cycles,
			expected.String(), expected.String())
		fmt.Fprintf(&input, "%d %d %d %d %d", f.Size, f.Alloc, f.Free, f.Count, f.Cycles)
		slotText(&input, f.Stack, true)
		input.WriteByte('\n')
		wants = append(wants, f.Want)
		return enc.Encode(f)
	}

	for length := 0; length <= 40; length++ {
		stack := make([]uintptr, length)
		for i := range stack {
			stack[i] = ^uintptr(0) - uintptr(2*i)
		}
		if length > 2 {
			stack[1] = 0
		}
		for _, f := range []fixture{
			{Size: 8, Alloc: 17, Free: 7, Count: 3, Cycles: 31},
			{Size: math.MaxInt64, Alloc: math.MinInt64, Free: 2, Count: -9, Cycles: math.MaxInt64},
			{Size: -1, Alloc: math.MinInt64, Free: math.MaxInt64, Count: math.MinInt64, Cycles: -1},
		} {
			f.Stack = stack
			if err := add(f); err != nil {
				return err
			}
		}
		if length <= 31 {
			if err := add(fixture{Size: 8, Alloc: 4, Free: 1, Stack: stack, Alias: true}); err != nil {
				return err
			}
		}
	}
	var pcs [32]uintptr
	n := runtime.Callers(1, pcs[:])
	if n == 0 || n >= len(pcs) {
		return fmt.Errorf("fixture captured %d genuine PCs", n)
	}
	if err := add(fixture{Size: 2, Count: 7, Stack: pcs[:n]}); err != nil {
		return err
	}

	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			stack := make([]uintptr, rng.IntN(41))
			for i := range stack {
				stack[i] = uintptr(rng.Uint32N(256))
			}
			f := fixture{Size: int64(rng.Uint64()), Alloc: int64(rng.Uint64()), Free: int64(rng.Uint64()),
				Count: int64(rng.Uint64()), Cycles: int64(rng.Uint64()), Stack: stack}
			if err := add(f); err != nil {
				return err
			}
		}
	}

	if err := vectors.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_PROFILE_COPY_ROWS", vectors.Name()); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_PROFILE_COPY_ROWS")
	const dir = "difftest/runtime/profile-record-copy/testdata/"
	if err := check.TestInPackage("runtime", "TestGoLeanProfileRecordCopy", dir+"export_test.go", dir+"profile_record_copy_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-runtime-profile-record-copy", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("row %d: Lean = %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d deterministic and seeded profile copies.\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
