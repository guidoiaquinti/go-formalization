package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/bits"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	A, B, Width, Chain, Nice, Cost, Linked int
	Length, Offset                         int
	Found                                  bool
}

func run() error {
	var rows []fixture
	var input bytes.Buffer
	add := func(a, b, width, chain, nice, cost, linked int) {
		r := fixture{A: a, B: b, Width: width, Chain: chain, Nice: nice, Cost: cost, Linked: linked, Length: 3}
		gain := 4
		lengths := []int{a, b}
		if linked == 0 {
			lengths = lengths[:1]
		}
		for i, length := range lengths {
			if i >= chain {
				break
			}
			length = min(width, length)
			offset := []int{40, 68}[i]
			// For this domain no length exceeds 20.
			extraLength := 0
			if length >= 11 {
				extraLength = 1
			}
			if length >= 19 {
				extraLength = 2
			}
			extraDistance := bits.Len(uint(offset)) - 2
			nextGain := max(1, cost)*length - extraDistance - 3 - extraLength
			if length > r.Length && (chain < 100 || nextGain > gain) {
				r.Length, r.Offset, r.Found = length, offset, true
				gain = nextGain
				if length >= min(nice, width) {
					break
				}
			}
		}
		rows = append(rows, r)
		fmt.Fprintln(&input, a, b, width, chain, nice, cost, linked)
	}
	for _, chain := range []int{0, 1, 2, 99, 100, 1024} {
		for _, nice := range []int{4, 8, 20} {
			for _, cost := range []int{0, 1, 2, 8} {
				add(5, 12, 16, chain, nice, cost, 1)
				add(0, 12, 12, chain, nice, cost, 0)
			}
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 20_000 {
			chains := []int{0, 1, 2, 99, 100, 1024}
			add(rng.Intn(21), rng.Intn(21), 4+rng.Intn(17), chains[rng.Intn(len(chains))],
				4+rng.Intn(17), rng.Intn(10), rng.Intn(2))
		}
	}
	for i, got := range check.LeanRows("godiff-flate-find-match", len(rows), &input) {
		r := rows[i]
		want := fmt.Sprintf("%d %d %t", r.Length, r.Offset, r.Found)
		if got != want {
			return fmt.Errorf("row %d %+v: Lean %q, want %q", i, r, got, want)
		}
	}
	f, err := os.CreateTemp("", "golean-find-match-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = gob.NewEncoder(f).Encode(rows)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_FIND_MATCH", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("compress/flate", "TestGoLeanFindMatch",
		"difftest/compress/flate/find-match/testdata/match_test.go")
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
