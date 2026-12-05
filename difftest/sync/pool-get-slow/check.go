package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func expected(pid int, primary [2]int, victim []int, private int) string {
	for _, value := range []int{primary[(pid+1)%2], primary[pid%2]} {
		if value > 1 {
			return fmt.Sprintf("%d false false", value)
		}
	}
	if pid >= len(victim) {
		return "0 false false"
	}
	if private != 0 {
		return fmt.Sprintf("%d true false", private)
	}
	for _, values := range [][]int{victim[pid:], victim[:pid]} {
		for _, value := range values {
			if value > 1 {
				return fmt.Sprintf("%d false false", value)
			}
		}
	}
	return "0 false true"
}

func run() error {
	const dir = "difftest/sync/pool-get-slow/testdata/"
	var input, goInput bytes.Buffer
	var outcomes []string
	for pid := range 3 {
		for size := range 3 {
			for code := range 81 {
				tags := [4]int{}
				for i, digits := 0, code; i < len(tags); i, digits = i+1, digits/3 {
					tags[i] = digits % 3
					if tags[i] == 2 {
						tags[i] += i
					}
				}
				for _, private := range []int{0, 6} {
					row := fmt.Sprintf("%d %d %d %d %d %d %d", pid, tags[0], tags[1], size, tags[2], tags[3], private)
					want := expected(pid, [2]int(tags[:2]), tags[2:2+size], private)
					fmt.Fprintln(&input, row)
					fmt.Fprintln(&goInput, row, want)
					outcomes = append(outcomes, want)
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-sync-pool-get-slow", len(outcomes), &input) {
		if got != outcomes[i] {
			return fmt.Errorf("row %d: Lean returned %q, want %q", i, got, outcomes[i])
		}
	}
	tmp, err := os.MkdirTemp("", "golean-pool-get-slow-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	path := filepath.Join(tmp, "input")
	if err := os.WriteFile(path, goInput.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_POOL_GET_SLOW_INPUT", path); err != nil {
		return err
	}
	if err := check.TestInPackage("sync", "TestGoLeanPoolGetSlow", dir+"export_test.go", dir+"probe_test.go"); err != nil {
		return err
	}
	fmt.Printf("%d deterministic Go and Lean getSlow profiles matched\n", len(outcomes))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
