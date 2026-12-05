package main

import (
	"fmt"
	"log"
	"math/rand/v2"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

//go:noinline
func captureProfilePCs(pcs []uintptr) int {
	return runtime.Callers(1, pcs)
}

func verifyRecord(record runtime.StackRecord, length int) error {
	got := record.Stack()
	if !slices.Equal(got, record.Stack0[:length]) || len(got) != length || cap(got) != len(record.Stack0) {
		return fmt.Errorf("length=%d capacity=%d, want length=%d capacity=%d", len(got), cap(got), length, len(record.Stack0))
	}
	// A zero-length view still aliases the same slots when resliced.
	view := got[:cap(got)]
	pos := max(0, length-1)
	original := view[pos]
	view[pos] ^= 1
	if record.Stack0[pos] != original^1 {
		return fmt.Errorf("returned view does not alias record slot %d", pos)
	}
	return nil
}

func slotRow(dst *strings.Builder, pcs []uintptr) {
	var digits [20]byte
	for i, pc := range pcs {
		if i != 0 {
			dst.WriteByte(' ')
		}
		dst.Write(strconv.AppendUint(digits[:0], uint64(pc), 10))
	}
}

func run() error {
	var input strings.Builder
	var expected strings.Builder
	count := 0
	add := func(record runtime.StackRecord, length int) error {
		if err := verifyRecord(record, length); err != nil {
			return fmt.Errorf("case %d: %w", count, err)
		}
		slotRow(&input, record.Stack0[:])
		input.WriteByte('\n')
		if count > 0 {
			expected.WriteByte('\n')
		}
		slotRow(&expected, record.Stack0[:length])
		count++
		return nil
	}

	for firstZero := 0; firstZero <= 32; firstZero++ {
		for _, tail := range []uintptr{0, 7, ^uintptr(0)} {
			var rec runtime.StackRecord
			for i := range rec.Stack0 {
				switch {
				case i < firstZero:
					rec.Stack0[i] = ^uintptr(0) - uintptr(i)
				case i > firstZero:
					rec.Stack0[i] = tail
				}
			}
			if err := add(rec, firstZero); err != nil {
				return err
			}
		}
	}
	var actual runtime.StackRecord
	n := captureProfilePCs(actual.Stack0[:])
	if n < 1 || n >= len(actual.Stack0) {
		return fmt.Errorf("fixture captured %d call PCs", n)
	}
	frame, _ := runtime.CallersFrames(actual.Stack()).Next()
	if frame.Function != "main.captureProfilePCs" {
		return fmt.Errorf("genuine record top frame = %q", frame.Function)
	}
	if err := add(actual, n); err != nil {
		return err
	}

	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			firstZero := rng.IntN(33)
			var rec runtime.StackRecord
			for i := range rec.Stack0 {
				if i != firstZero {
					rec.Stack0[i] = uintptr(1 + rng.Uint32N(255))
					if i > firstZero && rng.Uint32N(4) == 0 {
						rec.Stack0[i] = 0
					}
				}
			}
			if err := add(rec, firstZero); err != nil {
				return err
			}
		}
	}
	expectedRows := strings.Split(expected.String(), "\n")
	for i, row := range check.LeanRows("godiff-runtime-stack-record", count, strings.NewReader(input.String())) {
		if row != expectedRows[i] {
			return fmt.Errorf("case %d: Lean = %q, want %q", i, row, expectedRows[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d deterministic and seeded stack records.\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
