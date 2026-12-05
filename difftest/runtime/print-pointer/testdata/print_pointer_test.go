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

var pointerArena [4096]byte
var pointerRecord struct {
	first  int
	second [5]uint64
}

func TestGoLeanPrintPointer(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_RUNTIME_PRINT_POINTER"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	add := func(width int, p unsafe.Pointer) {
		t.Helper()
		got := runtime.CaptureGoLeanPrintPointer(width, p)
		address := uintptr(p)
		want := fmt.Sprintf("0x%0*x", max(width, 0), address)
		if got != want {
			t.Fatalf("width=%d: pointer output %q, want %q", width, got, want)
		}
		fmt.Fprintf(rows, "%d %d %d|%s\n", strconv.IntSize, width, address, got)
	}
	for _, width := range []int{-3, 0, 1, 2, 7, 8, 15, 16, 17, 31, 32, 63, 64, 98} {
		for _, pointer := range []unsafe.Pointer{
			nil, unsafe.Pointer(&pointerArena[0]), unsafe.Pointer(&pointerArena[1]),
			unsafe.Pointer(&pointerArena[15]), unsafe.Pointer(&pointerArena[16]),
			unsafe.Pointer(&pointerArena[255]), unsafe.Pointer(&pointerArena[256]),
			unsafe.Pointer(&pointerArena[4095]), unsafe.Pointer(&pointerRecord.first),
			unsafe.Pointer(&pointerRecord.second[4]),
		} {
			add(width, pointer)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			offset := random.IntN(len(pointerArena))
			add(random.IntN(103)-4, unsafe.Pointer(&pointerArena[offset]))
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
