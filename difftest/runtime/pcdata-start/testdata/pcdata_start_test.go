package runtime_test

import (
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"strings"
	"testing"
)

func TestGoLeanPCDataStart(t *testing.T) {
	var rows strings.Builder
	write := func(count, index uint32, offsets [8]uint32) {
		t.Helper()
		got := runtime.GoLeanPCDataStart(count, index, offsets)
		if got != offsets[index] {
			t.Fatalf("entry %d in %v: got %d, want %d", index, offsets[:count], got, offsets[index])
		}
		fmt.Fprint(&rows, index)
		for _, offset := range offsets[:count] {
			fmt.Fprintf(&rows, " %d", offset)
		}
		fmt.Fprintf(&rows, "|%d\n", got)
	}
	for count := uint32(1); count <= 8; count++ {
		for index := range count {
			write(count, index, [8]uint32{0, 1, 0x7f, 0x80, 0xff, 0x100, 0x7fff, 0xffff})
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			var offsets [8]uint32
			count := 1 + rng.IntN(len(offsets))
			for i := range count {
				offsets[i] = uint32(rng.IntN(1 << 16))
			}
			write(uint32(count), uint32(rng.IntN(count)), offsets)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_RUNTIME_PCDATA_START"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
