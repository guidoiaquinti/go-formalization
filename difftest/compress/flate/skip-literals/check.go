package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Counter, Chain, Index, End, MaxInsert, Count int
	Available, Fail                              bool
	Final, Tokens, Emitted, Inserted, Block      int
	FinalAvailable, OK                           bool
}

func bit(b bool) int {
	if b {
		return 1
	}
	return 0
}

func run() error {
	var rows []fixture
	var input bytes.Buffer
	add := func(counter, chain, index, end, maxInsert, count int, available, fail bool) {
		r := fixture{Counter: counter, Chain: chain, Index: index, End: end, MaxInsert: maxInsert,
			Count: count, Available: available, Fail: fail,
			Final: index, Tokens: count, Block: -1, FinalAvailable: available, OK: true}
		if counter > chain {
			steps := min(1+(counter-chain)/64, max(0, end-1-index))
			r.Emitted, r.Final, r.FinalAvailable = steps+1, index+steps, false
			r.Tokens += r.Emitted
			if untilBlock := 32768 - count; r.Emitted >= untilBlock {
				r.Block = index + untilBlock - 1
				if fail {
					r.Emitted, r.Final, r.Tokens, r.OK = untilBlock, r.Block, 32768, false
					r.FinalAvailable = untilBlock <= steps && available
				} else {
					r.Tokens -= 32768
				}
			}
			r.Inserted = min(r.Final-index, max(0, maxInsert-index))
		}
		rows = append(rows, r)
		fmt.Fprintln(&input, counter, chain, index, end, maxInsert, count, bit(available), bit(fail))
	}
	for _, delta := range []int{-1, 0, 1, 63, 64, 65, 65511} {
		for _, end := range []int{4, 5, 6, 16} {
			add(24+delta, 24, 4, end, end-3, 0, true, false)
		}
	}
	for _, count := range []int{32765, 32766, 32767} {
		add(88, 24, 4, 16, 13, count, true, false)
		add(88, 24, 4, 16, 13, count, true, true)
	}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 20_000 {
			index := 1 + rng.Intn(32)
			end := index + rng.Intn(32)
			add(rng.Intn(65536), 24+rng.Intn(1025), index, end, max(0, end-3), 0, rng.Intn(2) == 0, false)
		}
	}
	for i, got := range check.LeanRows("godiff-flate-skip-literals", len(rows), &input) {
		r := rows[i]
		want := fmt.Sprintf("%d %t %d %d %d %d %t", r.Final, r.FinalAvailable, r.Tokens, r.Emitted, r.Inserted, r.Block, r.OK)
		if got != want {
			return fmt.Errorf("row %d %+v: Lean %q, want %q", i, r, got, want)
		}
	}
	f, err := os.CreateTemp("", "golean-skip-literals-*")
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
	if err := os.Setenv("GOLEAN_SKIP_LITERALS", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("compress/flate", "TestGoLeanSkipLiterals",
		"difftest/compress/flate/skip-literals/testdata/skip_test.go")
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
