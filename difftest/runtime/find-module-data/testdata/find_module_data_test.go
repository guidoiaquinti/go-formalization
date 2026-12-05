package runtime_test

import (
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"strings"
	"testing"
)

func TestGoLeanFindModuleData(t *testing.T) {
	ranges := runtime.GoLeanModuleTextRanges()
	var live []runtime.GoLeanTextRange
	for _, bounds := range ranges {
		if bounds.Low < bounds.High {
			live = append(live, bounds)
		}
	}
	if len(live) == 0 {
		t.Fatal("no linked module range")
	}
	t.Logf("%d linked module ranges (%d nonempty)", len(ranges), len(live))
	var rows strings.Builder
	write := func(pc uintptr) {
		t.Helper()
		want := 0
		for i, bounds := range ranges {
			if pc >= bounds.Low && pc-bounds.Low < bounds.High-bounds.Low && bounds.Low < bounds.High {
				want = i + 1
				break
			}
		}
		got := runtime.GoLeanFindModuleData(pc)
		if got != want {
			t.Fatalf("pc %#x returned module %d, want %d", pc, got, want)
		}
		fmt.Fprint(&rows, pc)
		for _, bounds := range ranges {
			fmt.Fprintf(&rows, " %d %d", bounds.Low, bounds.High)
		}
		fmt.Fprintf(&rows, "|%d\n", got)
	}
	write(0)
	write(^uintptr(0))
	for _, bounds := range live {
		write(bounds.Low - 1)
		write(bounds.Low)
		write(bounds.High - 1)
		write(bounds.High)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			pc := uintptr(rng.Uint64())
			if i%2 == 0 {
				bounds := live[rng.IntN(len(live))]
				pc = bounds.Low + uintptr(rng.Uint64N(uint64(bounds.High-bounds.Low)))
			}
			write(pc)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_RUNTIME_FIND_MODULE_DATA"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
