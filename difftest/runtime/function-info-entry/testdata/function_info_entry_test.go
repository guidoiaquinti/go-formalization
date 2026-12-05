package runtime_test

import (
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanFunctionInfoEntry(t *testing.T) {
	if runtime.GOARCH == "wasm" {
		t.Skip("only native contiguous address mappings are modeled")
	}
	var rows strings.Builder
	write := func(base uintptr, offset uint32, got, want uintptr) {
		t.Helper()
		if got != want {
			t.Fatalf("entry at base %#x offset %#x: got %#x, want %#x", base, offset, got, want)
		}
		fmt.Fprintf(&rows, "%d %d %d|%d\n", strconv.IntSize, base, offset, got)
	}
	for _, c := range runtime.GoLeanFunctionInfoLinkedEntries() {
		write(c.Base, c.Offset, c.Got, c.Want)
	}
	for _, base := range []uintptr{0, 1, 0x4000, ^uintptr(0) - 1, ^uintptr(0)} {
		for _, offset := range []uint32{0, 1, 2, ^uint32(0)} {
			write(base, offset, runtime.GoLeanFunctionInfoEntry(base, offset), base+uintptr(offset))
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			base := uintptr(rng.Uint64())
			offset := rng.Uint32()
			write(base, offset, runtime.GoLeanFunctionInfoEntry(base, offset), base+uintptr(offset))
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_RUNTIME_FUNCTION_INFO_ENTRY"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
