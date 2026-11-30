package runtime_test

import (
	"bufio"
	"encoding/gob"
	"internal/runtime/gc"
	"io"
	"math"
	bigmath "math/big"
	"os"
	"runtime"
	"strconv"
	"testing"
)

func TestGoLeanSliceCapacity(t *testing.T) {
	if strconv.IntSize != 64 {
		t.Fatal("slice capacity fixture requires 64-bit int")
	}
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_SLICE_CAPACITY"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	expected := 140629
	if value := os.Getenv("GOLEAN_RUNTIME_SLICE_CAPACITY_COUNT"); value != "" {
		expected, err = strconv.Atoi(value)
		if err != nil || expected <= 0 {
			t.Fatalf("invalid fixture count %q", value)
		}
	}
	for i := 0; ; i++ {
		var c struct {
			Growth, NoScan      bool
			Size                uint64
			Requested, Capacity int64
			Want                string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && i == expected {
				t.Logf("%d direct native rows", i)
				return
			}
			t.Fatalf("row %d: %v", i, err)
		}
		if c.Growth {
			got := runtime.GoLeanNextslicecap(int(c.Requested), int(c.Capacity))
			want := expectedGrowth(c.Requested, c.Capacity)
			if int64(got) != want || strconv.FormatInt(want, 10) != c.Want {
				t.Fatalf("row %d requested %d capacity %d: Go %d, Lean %q, want %d", i, c.Requested, c.Capacity, got, c.Want, want)
			}
			continue
		}
		got := uint64(runtime.GoLeanRoundupsize(uintptr(c.Size), c.NoScan))
		want := expectedRounding(c.Size, c.NoScan)
		if got != want || strconv.FormatUint(want, 10) != c.Want {
			t.Fatalf("row %d size %d noscan %t: Go %d, Lean %q, want %d", i, c.Size, c.NoScan, got, c.Want, want)
		}
	}
}

func expectedRounding(size uint64, noscan bool) uint64 {
	if size <= 32760 {
		header := uint64(0)
		if !noscan && size > 512 {
			header = 8
		}
		for _, class := range gc.SizeClassToSize {
			if uint64(class) >= size+header {
				return uint64(class) - header
			}
		}
		panic("size class table has no upper bound")
	}
	if size > math.MaxUint64-8191 {
		return size
	}
	pages := size / 8192
	if size%8192 != 0 {
		pages++
	}
	return pages * 8192
}

// Use an arbitrary-precision recurrence and explicit overflow corrections.
// floor((5*capacity+768)/4) is the next capacity when the shifted sum fits.
func expectedGrowth(request, oldCap int64) int64 {
	if oldCap > math.MaxInt64/2 || request > 2*oldCap {
		return request
	}
	if oldCap < 256 {
		return 2 * oldCap
	}
	modulusQuarter := new(bigmath.Int).Lsh(bigmath.NewInt(1), 62)
	capacity := oldCap
	var next bigmath.Int
	for capacity < request {
		next.Mul(bigmath.NewInt(capacity), bigmath.NewInt(5))
		next.Add(&next, bigmath.NewInt(768))
		next.Rsh(&next, 2)
		if capacity > math.MaxInt64-768 {
			next.Sub(&next, modulusQuarter)
		}
		if !next.IsInt64() {
			return request
		}
		capacity = next.Int64()
	}
	return capacity
}
