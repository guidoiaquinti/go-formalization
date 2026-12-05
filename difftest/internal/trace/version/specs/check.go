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

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Version uint32
	Indices string
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(version uint32) {
		fmt.Fprintln(&input, version)
		cases = append(cases, testCase{Version: version})
	}
	for version := range 64 {
		add(uint32(version))
	}
	add(math.MaxUint32)
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			add(random.Uint32())
		}
	}
	for i, got := range check.LeanRows("godiff-trace-version-specs", len(cases), &input) {
		cases[i].Indices = got
	}
	dir, err := os.MkdirTemp("", "golean-trace-version-specs-")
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
	if err := os.Setenv("GOLEAN_TRACE_SPECS_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/version/specs/testdata/specs_test.go"
	if err := check.TestInPackage("internal/trace/version", "TestGoLeanSpecs", fixture); err != nil {
		return err
	}
	fmt.Printf("Matched %d trace specification selections\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
