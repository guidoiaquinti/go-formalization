package main

import (
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func slotText(dst *strings.Builder, slots []uintptr, leadingSpace bool) {
	var digits [20]byte
	for i, pc := range slots {
		if leadingSpace || i > 0 {
			dst.WriteByte(' ')
		}
		dst.Write(strconv.AppendUint(digits[:0], uint64(pc), 10))
	}
}

func run() error {
	var input, expected strings.Builder
	var rows int
	checkRecord := func(record runtime.MemProfileRecord, firstZero int) error {
		want := record.Stack0[:firstZero]
		stack := record.Stack()
		if !slices.Equal(stack, want) || cap(stack) != len(record.Stack0) {
			return fmt.Errorf("case %d: stack length=%d capacity=%d, want length=%d capacity=%d",
				rows, len(stack), cap(stack), len(want), len(record.Stack0))
		}
		fmt.Fprintf(&input, "%d %d %d %d", record.AllocBytes, record.FreeBytes, record.AllocObjects, record.FreeObjects)
		slotText(&input, record.Stack0[:], true)
		input.WriteByte('\n')
		if rows > 0 {
			expected.WriteByte('\n')
		}
		slotText(&expected, want, false)
		rows++

		// Reslicing an empty view is also permitted and must preserve aliasing.
		full := stack[:cap(stack)]
		index := max(0, firstZero-1)
		value := full[index] ^ 1
		full[index] = value
		if record.Stack0[index] != value {
			return fmt.Errorf("returned stack view did not alias slot %d", index)
		}
		return nil
	}

	counters := []runtime.MemProfileRecord{
		{},
		{AllocBytes: 161, FreeBytes: 28, AllocObjects: 5, FreeObjects: 2},
		{AllocBytes: math.MaxInt64, FreeBytes: math.MaxInt64 - 17, AllocObjects: math.MaxInt64, FreeObjects: math.MaxInt64},
	}
	for length := 0; length <= 32; length++ {
		for _, record := range counters {
			for i := range record.Stack0 {
				if i != length {
					record.Stack0[i] = ^uintptr(0) - uintptr(i)
				}
			}
			if err := checkRecord(record, length); err != nil {
				return err
			}
		}
	}
	var fixture runtime.MemProfileRecord
	length := runtime.Callers(1, fixture.Stack0[:])
	if length == 0 || length == len(fixture.Stack0) {
		return fmt.Errorf("own goroutine produced %d fixture PCs", length)
	}
	frame, _ := runtime.CallersFrames(fixture.Stack()).Next()
	if frame.Function != "main.run" {
		return fmt.Errorf("captured stack top %q, want main.run", frame.Function)
	}
	if err := checkRecord(fixture, length); err != nil {
		return err
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			firstZero := rng.IntN(33)
			record := counters[rng.IntN(len(counters))]
			for i := range record.Stack0 {
				if i != firstZero {
					record.Stack0[i] = uintptr(1 + rng.Uint32N(255))
					if i > firstZero && rng.Uint32N(4) == 0 {
						record.Stack0[i] = 0
					}
				}
			}
			if err := checkRecord(record, firstZero); err != nil {
				return err
			}
		}
	}
	wantRows := strings.Split(expected.String(), "\n")
	for i, got := range check.LeanRows("godiff-runtime-mem-profile-stack", rows, strings.NewReader(input.String())) {
		if got != wantRows[i] {
			return fmt.Errorf("case %d: Lean = %q, want %q", i, got, wantRows[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d deterministic and seeded memory profile stacks.\n", rows)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
