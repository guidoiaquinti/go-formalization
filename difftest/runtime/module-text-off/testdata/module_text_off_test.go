package runtime_test

import (
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"strings"
	"testing"
)

func TestGoLeanModuleTextOff(t *testing.T) {
	if runtime.GOARCH == "wasm" {
		t.Skip("only native text mapping is modeled")
	}
	var rows strings.Builder
	const base = uintptr(0x1000)
	write := func(pc uintptr, sections []runtime.GoLeanOffsetSection, want uint32, covered bool) {
		t.Helper()
		got, ok := runtime.GoLeanModuleTextOff(base, pc, sections)
		if got != want || ok != covered {
			t.Fatalf("sections %+v PC %#x: offset %d (%t), want %d (%t)", sections, pc, got, ok, want, covered)
		}
		fmt.Fprintf(&rows, "%d %d", base, pc)
		for _, section := range sections {
			fmt.Fprintf(&rows, " %d %d %d", section.Start, section.End, section.Base)
		}
		fmt.Fprintf(&rows, "|%d:%t\n", got, ok)
	}
	first := runtime.GoLeanOffsetSection{Start: 0, End: 10, Base: 0x4100}
	second := runtime.GoLeanOffsetSection{Start: 20, End: 30, Base: 0x8100}
	write(base+7, nil, 7, true)
	write(base-1, nil, ^uint32(0), true)
	write(base+7, []runtime.GoLeanOffsetSection{first}, 7, true)
	two := []runtime.GoLeanOffsetSection{first, second}
	write(first.Base-1, two, 0, false)
	write(first.Base, two, 0, true)
	write(first.Base+9, two, 9, true)
	write(first.Base+10, two, 0, false)
	write(second.Base-1, two, 0, false)
	write(second.Base, two, 20, true)
	write(second.Base+10, two, 30, true)
	write(second.Base+11, two, uint32(second.Base+11-base), true)
	third := runtime.GoLeanOffsetSection{Start: 30, End: 40, Base: second.Base + 10}
	write(third.Base, []runtime.GoLeanOffsetSection{first, second, third}, 30, true)
	write(third.Base+10, []runtime.GoLeanOffsetSection{first, second, third}, 40, true)
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			firstLength := uintptr(1 + rng.IntN(63))
			secondStart := firstLength + 1 + uintptr(rng.IntN(63))
			secondLength := uintptr(1 + rng.IntN(63))
			firstBase := uintptr(0x4100 + rng.IntN(1024))
			secondBase := uintptr(0x8100 + rng.IntN(1024))
			sections := []runtime.GoLeanOffsetSection{
				{Start: 0, End: firstLength, Base: firstBase},
				{Start: secondStart, End: secondStart + secondLength, Base: secondBase},
			}
			switch rng.IntN(4) {
			case 0:
				delta := uintptr(rng.IntN(int(firstLength)))
				write(firstBase+delta, sections, uint32(delta), true)
			case 1:
				delta := uintptr(rng.IntN(int(secondLength) + 1))
				write(secondBase+delta, sections, uint32(secondStart+delta), true)
			case 2:
				write(firstBase+firstLength+uintptr(rng.IntN(63)), sections, 0, false)
			case 3:
				pc := secondBase + secondLength + 1 + uintptr(rng.IntN(63))
				write(pc, sections, uint32(pc-base), true)
			}
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_RUNTIME_MODULE_TEXT_OFF"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
