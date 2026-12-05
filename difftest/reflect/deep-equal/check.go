package main

import (
	"bytes"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input strings.Builder
	var fixtures []string
	appendCase := func(mode, x, y int) {
		row := fmt.Sprintf("%d %d %d", mode, x, y)
		fmt.Fprintln(&input, row)
		fixtures = append(fixtures, row)
	}
	for mode := range 20 {
		for x := range 3 {
			for y := range 3 {
				appendCase(mode, x, y)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			appendCase(random.IntN(20), random.IntN(10), random.IntN(10))
		}
	}
	tmp, err := os.MkdirTemp("", "golean-reflect-deep-equal-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if err := os.WriteFile(filepath.Join(tmp, "input"), []byte(input.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_REFLECT_DEEP_EQUAL_DIR", tmp); err != nil {
		return err
	}
	if err := check.TestInPackage("reflect", "TestGoLeanReflectDeepEqual", "difftest/reflect/deep-equal/testdata/bridge_test.go", "difftest/reflect/deep-equal/testdata/probe_test.go"); err != nil {
		return err
	}
	goOutput, err := os.ReadFile(filepath.Join(tmp, "output"))
	if err != nil {
		return err
	}
	modelInput, err := os.ReadFile(filepath.Join(tmp, "programs"))
	if err != nil {
		return err
	}
	expected := strings.Split(strings.TrimSuffix(string(goOutput), "\n"), "\n")
	if len(expected) != len(fixtures) {
		return fmt.Errorf("Go returned %d rows, want %d", len(expected), len(fixtures))
	}
	for i, got := range check.LeanRows("godiff-reflect-deep-equal", len(expected), bytes.NewReader(modelInput)) {
		if got != expected[i] {
			return fmt.Errorf("row %d (%s): Lean %q, Go %q", i, fixtures[i], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic reflection equality fixtures matched across two declarations\n", len(expected))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
