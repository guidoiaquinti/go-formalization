package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode, Flags, Mask int
	Want              string
}

func bit(n, i int) bool { return n/(1<<i)%2 == 1 }

func (c fixture) expected() string {
	named := c.Mode == 1 || c.Mode == 11
	parameter := c.Mode == 8 || c.Mode == 9 || c.Mode == 13
	interfaceType := parameter || c.Mode == 10 || c.Mode == 11 || c.Mode == 12
	basic := c.Mode <= 2 || c.Mode == 5 || c.Mode == 6 || c.Mode == 7
	typed := c.Mode != 0 || !bit(c.Flags, 6)
	parts := []string{}
	add := func(b bool) { parts = append(parts, strconv.FormatBool(b)) }
	add(c.Mode != 6 && c.Mode != 7)
	add(named || parameter || basic)
	add(!named && !parameter)
	add(typed)
	add(!typed)
	add(!typed && (bit(c.Flags, 1) || bit(c.Flags, 3) || bit(c.Flags, 4)))
	add(parameter)
	if c.Mode == 4 || c.Mode == 13 {
		parts = append(parts, "panic")
		if c.Mode == 13 {
			add(false)
		} else {
			parts = append(parts, "panic")
		}
		for range 10 {
			parts = append(parts, "panic")
		}
		return strings.Join(parts, "|")
	}
	add(interfaceType)
	add(interfaceType && !parameter)
	test := func(indices ...int) bool {
		if c.Mode > 2 {
			return false
		}
		for _, i := range indices {
			if bit(c.Flags, i) {
				return true
			}
		}
		return false
	}
	var selected []int
	for i := range 7 {
		if bit(c.Mask, i) {
			selected = append(selected, i)
		}
	}
	add(test(selected...))
	for _, indices := range [][]int{{0}, {1}, {2}, {3}, {4}, {1, 3, 4}, {5}, {1, 3}, {0, 1, 3, 4, 5}} {
		add(test(indices...))
	}
	return strings.Join(parts, "|")
}

func main() {
	f, err := os.CreateTemp("", "golean-basic-predicates-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	count := 0
	for mode := range 14 {
		var input bytes.Buffer
		var wants []string
		flagsCount, maskCount := 1, 128
		if mode <= 2 {
			flagsCount = 128
		}
		for flags := range flagsCount {
			for mask := range maskCount {
				c := fixture{Mode: mode, Flags: flags, Mask: mask}
				c.Want = c.expected()
				wants = append(wants, c.Want)
				must(enc.Encode(c))
				fmt.Fprintln(&input, mode, flags, mask)
			}
		}
		for i, got := range check.LeanRows("godiff-go-types-basic-predicates", len(wants), &input) {
			if got != wants[i] {
				log.Fatalf("mode %d row %d: Lean %q, want %q", mode, i, got, wants[i])
			}
		}
		count += len(wants)
	}
	must(writer.Flush())
	must(f.Close())
	fmt.Printf("%d exhaustive Lean basic-predicate receipts\n", count)
	must(os.Setenv("GOLEAN_BASIC_PREDICATES", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanBasicPredicates", "difftest/go/types/basic-predicates/testdata/predicates_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
