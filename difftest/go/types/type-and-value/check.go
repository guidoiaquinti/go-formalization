package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

// One row for each defined operand mode, with bits in driver predicate order.
var ordinary = [256]int{1: 0x01, 2: 0x04, 3: 0x02, 4: 0x08, 5: 0x68, 6: 0xc8, 7: 0x08, 9: 0x88, 10: 0x08}

func main() {
	var input strings.Builder
	for mode := range ordinary {
		fmt.Fprintln(&input, mode, 0)
		fmt.Fprintln(&input, mode, 1)
	}
	for i, got := range check.LeanRows("godiff-go-types-type-and-value", 512, strings.NewReader(input.String())) {
		mode, canonical := i/2, i%2 == 1
		want := ordinary[mode]
		if mode == 7 && canonical {
			want |= 0x10
		}
		if got != strconv.Itoa(want) {
			log.Fatalf("mode %d canonical nil %t: Lean %q want %#02x", mode, canonical, got, want)
		}
	}
	const bridge = "difftest/go/types/type-and-value/testdata/mode_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanTypeAndValueMetadata", bridge); err != nil {
		log.Fatal(err)
	}
	fmt.Println("512 exhaustive Lean metadata rows and 2,560 pinned native rows")
}
