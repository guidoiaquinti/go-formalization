package main

import (
	"bytes"
	"fmt"
	"log"
	"math/rand"
	"os"
	"path/filepath"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	dir, err := os.MkdirTemp("", "golean-deflate-lazy-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "cases")
	var input, goInput bytes.Buffer
	var want []string
	add := func(index, available, insert, level int, sync, pending bool) {
		end := index + available
		nextInsert, syncCode := insert, 0
		if sync {
			nextInsert, syncCode = end-3, 1
		}
		fmt.Fprintln(&input, index, end, insert, syncCode)
		fmt.Fprintln(&goInput, index, end, insert, sync, level, pending, nextInsert)
		want = append(want, fmt.Sprint(index, " ", nextInsert))
	}
	for level := 7; level <= 9; level++ {
		for available := range 262 {
			for _, index := range []int{1, 32768, 65536 - available} {
				for _, pending := range []bool{false, true} {
					add(index, available, -3, level, false, pending)
				}
			}
		}
		for _, index := range []int{0, 1, 2, 3, 32768, 65536} {
			add(index, 0, index+1, level, true, false)
		}
	}
	for _, seed := range []int64{7, 71, 701, 7001, 70001} {
		rng := rand.New(rand.NewSource(seed))
		for range 10000 {
			sync := rng.Intn(2) == 0
			available := 0
			if !sync {
				available = rng.Intn(262)
			}
			add(1+rng.Intn(65536-available), available, rng.Intn(65537)-3,
				7+rng.Intn(3), sync, !sync && rng.Intn(2) == 0)
		}
	}
	for i, got := range check.LeanRows("godiff-flate-deflate-lazy", len(want), &input) {
		if got != want[i] {
			return fmt.Errorf("row %d: Lean %q, want %q", i+1, got, want[i])
		}
	}
	if err := os.WriteFile(path, goInput.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_DEFLATE_LAZY_CASES", path); err != nil {
		return err
	}
	if err := check.TestInPackage("compress/flate", "TestGoLeanDeflateLazy",
		"difftest/compress/flate/deflate-lazy/testdata/lazy_test.go"); err != nil {
		return err
	}
	fmt.Printf("%d lazy-deflate early-return cases passed\n", len(want))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
