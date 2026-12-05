package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type request struct{ Flags, Mode, Token int }

type testCase struct {
	Requests []request
	Want     string
}

func spec(requests []request) string {
	cache := map[int]string{}
	rows := make([]string, len(requests))
	for i, r := range requests {
		value, cached := cache[r.Flags]
		panicked := false
		if !cached {
			switch r.Mode {
			case 0:
				value = fmt.Sprintf("s:%d", r.Token)
			case 1:
				value = fmt.Sprintf("e:%d", r.Token)
			case 2:
				value, panicked = "-", true
			}
			cache[r.Flags] = value
		}
		rows[i] = fmt.Sprintf("%t:%t:%s", !cached, panicked, value)
	}
	return strings.Join(rows, "|")
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(requests []request) {
		input.WriteByte('0')
		for _, r := range requests {
			fmt.Fprintf(&input, " %d %d %d", r.Flags, r.Mode, r.Token)
		}
		fmt.Fprintln(&input)
		cases = append(cases, testCase{requests, spec(requests)})
	}
	for first := range 3 {
		for second := range 3 {
			add([]request{{math.MinInt, first, 1}, {math.MaxInt, second, 2}, {math.MinInt, second, 3}, {math.MaxInt, first, 4}})
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			keys := [...]int{int(random.Uint64()), int(random.Uint64()), 0}
			requests := make([]request, 1+random.IntN(7))
			for i := range requests {
				requests[i] = request{keys[random.IntN(len(keys))], random.IntN(3), 1 + random.IntN(31)}
			}
			add(requests)
		}
	}
	for i, got := range check.LeanRows("godiff-traceviewer-mmu-cache", len(cases), &input) {
		if got != cases[i].Want {
			return fmt.Errorf("case %d %+v: Lean returned %q", i, cases[i], got)
		}
	}
	dir, err := os.MkdirTemp("", "golean-traceviewer-mmu-cache-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	data, err := json.Marshal(cases)
	if err != nil {
		return err
	}
	path := filepath.Join(dir, "cases.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_TRACEVIEWER_MMU_CACHE_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/traceviewer/mmu-cache/testdata/mmu_cache_test.go"
	if err := check.TestInPackage("internal/trace/traceviewer", "TestGoLeanMMUCache", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched MMU cache behavior on %d profiles\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
