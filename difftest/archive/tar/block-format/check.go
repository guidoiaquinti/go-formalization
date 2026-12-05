package main

import (
	"bufio"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input strings.Builder
	profiles := 0
	add := func(seed, kind, checksum, flags int) {
		fmt.Fprintf(&input, "%d %d %d %d %d\n", strconv.IntSize, seed, kind, checksum, flags)
		profiles++
	}
	for kind := range 5 {
		for checksum := range 3 {
			for flags := 1; flags <= 31; flags++ {
				add(flags, kind, checksum, flags)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 512))
		for range 16800 {
			add(random.IntN(1<<24), random.IntN(5), random.IntN(3), random.IntN(31)+1)
		}
	}
	dir, err := os.MkdirTemp("", "golean-tar-block-format-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "profiles")
	resultPath := filepath.Join(dir, "go-results")
	if err := os.WriteFile(path, []byte(input.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_TAR_FORMAT_INPUT", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_TAR_FORMAT_INPUT")
	if err := os.Setenv("GOLEAN_TAR_FORMAT_OUTPUT", resultPath); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_TAR_FORMAT_OUTPUT")
	if err := check.TestInPackage("archive/tar", "TestGoLeanBlockFormat", "difftest/archive/tar/block-format/testdata/format_test.go"); err != nil {
		return err
	}
	result, err := os.Open(resultPath)
	if err != nil {
		return err
	}
	defer result.Close()
	expected := bufio.NewScanner(result)
	for i, got := range check.LeanRows("godiff-tar-block-format", profiles, strings.NewReader(input.String())) {
		if !expected.Scan() {
			return fmt.Errorf("no Go result for profile %d: %v", i, expected.Err())
		}
		if want := expected.Text(); got != want {
			return fmt.Errorf("profile %d: Lean=%q, Go=%q", i, got, want)
		}
	}
	if expected.Scan() || expected.Err() != nil {
		return fmt.Errorf("unexpected trailing Go result: %v", expected.Err())
	}
	fmt.Printf("%d tar block format profiles matched in Go and Lean\n", profiles)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
