package runtime_test

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"strconv"
	"testing"
	"unsafe"
)

var sliceArena [4096]byte

func TestGoLeanPrintSlice(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_RUNTIME_PRINT_SLICE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	add := func(width int, s []byte) {
		t.Helper()
		got := runtime.CaptureGoLeanPrintSlice(width, s)
		address := uintptr(unsafe.Pointer(unsafe.SliceData(s)))
		want := fmt.Sprintf("[%d/%d]0x%0*x", len(s), cap(s), max(width, 0), address)
		if got != want {
			t.Fatalf("width=%d: slice output %q, want %q", width, got, want)
		}
		fmt.Fprintf(rows, "%d %d %d %d %d|%s\n", strconv.IntSize, width, len(s), cap(s), address, got)
	}
	for _, width := range []int{-3, 0, 1, 2, 7, 8, 15, 16, 17, 31, 32, 63, 64, 98} {
		for _, slice := range [][]byte{
			nil, sliceArena[:0:0], sliceArena[1:1:1], sliceArena[3:3:7],
			sliceArena[15:16:17], sliceArena[16:19:24], sliceArena[256:1024],
			sliceArena[:], sliceArena[4095:], sliceArena[4000:4002:4090],
		} {
			add(width, slice)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			offset := random.IntN(len(sliceArena))
			capacity := random.IntN(len(sliceArena) - offset + 1)
			length := random.IntN(capacity + 1)
			add(random.IntN(103)-4, sliceArena[offset:offset+length:offset+capacity])
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
