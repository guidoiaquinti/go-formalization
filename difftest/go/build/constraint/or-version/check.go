package main

import (
	"bytes"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var wire bytes.Buffer
	var expected []string
	record := func(x, y int) {
		fmt.Fprintln(&wire, x, y)
		expected = append(expected, strconv.Itoa(min(x, y))+" "+strconv.Itoa(max(x, y)))
	}
	boundaries := []int{math.MinInt, math.MinInt + 1, -2, -1, 0, 1, 27, math.MaxInt - 1, math.MaxInt}
	for _, x := range boundaries {
		for _, y := range boundaries {
			record(x, y)
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			record(int(random.Uint64()), int(random.Uint64()))
		}
	}
	file, err := os.CreateTemp("", "golean-or-version-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.Write(wire.Bytes())
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_OR_VERSION_CASES", file.Name()); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-constraint-or-version", len(expected), &wire) {
		if got != expected[i] {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	const fixture = "difftest/go/build/constraint/or-version/testdata/or_version_test.go"
	if err := check.TestInPackage("go/build/constraint", "TestGoLeanVersionBounds", fixture); err != nil {
		return err
	}
	fmt.Printf("%d Go and Lean version pairs matched for both helpers\n", len(expected))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
