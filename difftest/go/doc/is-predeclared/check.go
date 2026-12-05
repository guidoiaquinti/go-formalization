package main

import (
	"fmt"
	"go/doc"
	"go/types"
	"log"
	"math/rand/v2"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func compare() error {
	var input strings.Builder
	var names []string
	var expected []bool
	add := func(name string) {
		names = append(names, name)
		expected = append(expected, types.Universe.Lookup(name) != nil)
		input.WriteByte('0')
		for i := range len(name) {
			fmt.Fprintf(&input, " %d", name[i])
		}
		input.WriteByte('\n')
	}

	for _, name := range []string{"", "_", "if", "range", "unsafe", "Sizeof", "assert", "trace"} {
		add(name)
	}
	for b := range 256 {
		add(string([]byte{byte(b)}))
	}
	universe := types.Universe.Names()
	for _, name := range universe {
		add(name)
		add(strings.ToUpper(name))
		add(name + "\x00")
		for i := range len(name) {
			add(name[:i] + name[i+1:])
			for b := range 256 {
				add(name[:i] + string([]byte{byte(b)}) + name[i+1:])
			}
		}
	}
	boundaries := len(names)
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			var name []byte
			if i%2 == 0 {
				name = make([]byte, random.IntN(33))
				for j := range name {
					name[j] = byte(random.Uint32())
				}
			} else {
				name = []byte(universe[random.IntN(len(universe))])
				for range random.IntN(4) {
					name[random.IntN(len(name))] = byte(random.Uint32())
				}
			}
			add(string(name))
		}
	}

	for i, got := range check.LeanRows("godiff-doc-is-predeclared", len(names), strings.NewReader(input.String())) {
		name, want := names[i], expected[i]
		native := doc.IsPredeclared(name)
		if native != want || got != strconv.FormatBool(want) {
			return fmt.Errorf("IsPredeclared(%q): Go=%t Lean=%q universe=%t", name, native, got, want)
		}
	}
	fmt.Printf("go/doc.IsPredeclared: %d boundaries and %d sampled names agree (PCG seeds 17, 103, 2027, stream 0)\n",
		boundaries, len(names)-boundaries)
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
