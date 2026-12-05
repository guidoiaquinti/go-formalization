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

func TestGoLeanPCValueCacheKey(t *testing.T) {
	var rows strings.Builder
	const width = strconv.IntSize / 8
	write := func(pc uintptr) {
		t.Helper()
		got := runtime.GoLeanPCValueCacheKey(pc)
		want := (pc & width) / width
		if got != want {
			t.Fatalf("pc %#x: key %d, want %d", pc, got, want)
		}
		fmt.Fprintf(&rows, "%d %d|%d\n", width, pc, got)
	}
	for i := range uintptr(64) {
		write(i)
		write(^uintptr(0) - i)
	}
	for bit := range strconv.IntSize {
		power := uintptr(1) << bit
		write(power - 1)
		write(power)
		write(power + 1)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			write(uintptr(rng.Uint64()))
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_RUNTIME_PCVALUE_CACHE_KEY"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
