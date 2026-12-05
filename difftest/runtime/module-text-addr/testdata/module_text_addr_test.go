package runtime_test

import (
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"strings"
	"testing"
)

func TestGoLeanModuleTextAddr(t *testing.T) {
	if runtime.GOARCH == "wasm" {
		t.Skip("only native text mapping is modeled")
	}
	var rows strings.Builder
	const base, end = 0x1000, 0x9000
	write := func(off uint32, sections []runtime.GoLeanTextSection, want uintptr) {
		t.Helper()
		got := runtime.GoLeanModuleTextAddr(base, end, off, sections)
		if got != want {
			t.Fatalf("sections %+v offset %#x: address %#x, want %#x", sections, off, got, want)
		}
		fmt.Fprintf(&rows, "%d %d", base, off)
		for _, section := range sections {
			fmt.Fprintf(&rows, " %d %d %d", section.Start, section.End, section.Base)
		}
		fmt.Fprintf(&rows, "|%d\n", got)
	}
	write(7, nil, base+7)
	first := runtime.GoLeanTextSection{Start: 0, End: 10, Base: 0x4100}
	second := runtime.GoLeanTextSection{Start: 20, End: 30, Base: 0x8100}
	write(7, []runtime.GoLeanTextSection{first}, base+7)
	for _, c := range []struct {
		off  uint32
		want uintptr
	}{
		{0, first.Base}, {9, first.Base + 9}, {10, base + 10}, {19, base + 19},
		{20, second.Base}, {29, second.Base + 9}, {30, second.Base + 10}, {31, base + 31},
	} {
		write(c.off, []runtime.GoLeanTextSection{first, second}, c.want)
	}
	second.Start = first.End
	write(uint32(first.End), []runtime.GoLeanTextSection{first, second}, second.Base)
	third := runtime.GoLeanTextSection{Start: 40, End: 49, Base: 0x8800}
	write(30, []runtime.GoLeanTextSection{first, second, third}, base+30)
	write(49, []runtime.GoLeanTextSection{first, second, third}, third.Base+9)
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			firstLength := uintptr(1 + rng.IntN(63))
			secondStart := firstLength + 1 + uintptr(rng.IntN(63))
			secondLength := uintptr(1 + rng.IntN(63))
			firstBase := uintptr(0x4100 + rng.IntN(1024))
			secondBase := uintptr(0x8100 + rng.IntN(1024))
			sections := []runtime.GoLeanTextSection{
				{Start: 0, End: firstLength, Base: firstBase},
				{Start: secondStart, End: secondStart + secondLength, Base: secondBase},
			}
			var off, want uintptr
			switch rng.IntN(3) {
			case 0:
				off = uintptr(rng.IntN(int(firstLength)))
				want = firstBase + off
			case 1:
				relative := uintptr(rng.IntN(int(secondLength) + 1))
				off, want = secondStart+relative, secondBase+relative
			case 2:
				off = firstLength + uintptr(rng.IntN(int(secondStart-firstLength)))
				want = base + off
			}
			write(uint32(off), sections, want)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_RUNTIME_MODULE_TEXT_ADDR"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
