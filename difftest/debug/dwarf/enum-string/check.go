package main

import (
	"debug/dwarf"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	attr  dwarf.Attr
	class dwarf.Class
}

func run() error {
	var fixtures []fixture
	for i := 0; i < 256; i++ {
		fixtures = append(fixtures, fixture{dwarf.Attr(i), dwarf.Class(i - 32)})
	}
	fixtures = append(fixtures, fixture{math.MaxUint32, math.MinInt}, fixture{1, math.MaxInt})
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			fixtures = append(fixtures, fixture{dwarf.Attr(random.Uint32()), dwarf.Class(random.Uint64())})
		}
	}
	var input strings.Builder
	for _, f := range fixtures {
		fmt.Fprintf(&input, "%d %d\n", f.attr, f.class)
	}
	for i, got := range check.LeanRows("godiff-dwarf-enum-string", len(fixtures), strings.NewReader(input.String())) {
		f := fixtures[i]
		want := strings.Join([]string{f.attr.String(), f.attr.GoString(), f.class.String(), f.class.GoString()}, " ")
		if got != want {
			return fmt.Errorf("attribute %#x and class %d: Lean %q, Go %q", uint32(f.attr), int(f.class), got, want)
		}
		if f.class < 0 && f.class.String() != fmt.Sprintf("Class(%d)", int(f.class)) {
			return fmt.Errorf("negative class %d did not use signed decimal", int(f.class))
		}
	}
	if dwarf.Attr(math.MaxUint32).String() != "Attr(4294967295)" ||
		dwarf.AttrSibling.GoString() != "dwarf.AttrSibling" ||
		dwarf.ClassString.GoString() != "dwarf.ClassString" {
		return fmt.Errorf("DWARF enum formatting control failed")
	}
	fmt.Printf("%d deterministic DWARF enum fixtures matched across four declarations\n", len(fixtures))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
