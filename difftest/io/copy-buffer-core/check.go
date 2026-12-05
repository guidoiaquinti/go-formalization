package main

import (
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type step struct{ read, readErr, written, writeErr int }

func expected(script []step) (total, tag, reads, writes int) {
	for _, step := range script {
		reads++
		if step.read > 0 {
			writes++
			if step.written < 0 || step.written > step.read {
				if step.writeErr == 0 {
					return total, 5, reads, writes
				}
				return total, step.writeErr, reads, writes
			}
			total += step.written
			if step.writeErr != 0 {
				return total, step.writeErr, reads, writes
			}
			if step.written != step.read {
				return total, 4, reads, writes
			}
		}
		if step.readErr != 0 {
			if step.readErr == 1 {
				return total, 0, reads, writes
			}
			return total, step.readErr, reads, writes
		}
	}
	return total, 0, reads + 1, writes
}

func run() error {
	var input, goInput strings.Builder
	var rows []string
	record := func(script []step) {
		n, tag, reads, writes := expected(script)
		fmt.Fprint(&input, 0)
		fmt.Fprintf(&goInput, "%d %d %d %d", n, tag, reads, writes)
		for _, step := range script {
			wire := fmt.Sprintf(" %d %d %d %d", step.read, step.readErr, step.written, step.writeErr)
			input.WriteString(wire)
			goInput.WriteString(wire)
		}
		input.WriteByte('\n')
		goInput.WriteByte('\n')
		rows = append(rows, fmt.Sprintf("%d %d", n, tag))
	}
	for _, script := range [][]step{nil, {{0, 0, 0, 0}, {12, 1, 12, 0}}, {{1, 2, 1, 3}},
		{{2, 1, 1, 0}}, {{2, 0, 3, 0}}, {{2, 1, -1, 3}}} {
		record(script)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 16800 {
			script := make([]step, random.IntN(7))
			for i := range script {
				n := random.IntN(13)
				written, failure := n, 0
				if random.IntN(3) != 0 {
					written = random.IntN(n+3) - 1
				}
				if random.IntN(4) == 0 {
					failure = 3
				}
				script[i] = step{n, random.IntN(3), written, failure}
			}
			record(script)
		}
	}
	for i, got := range check.LeanRows("godiff-io-copy-buffer-core", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			return fmt.Errorf("profile %d: Lean=%q, want %q", i, got, rows[i])
		}
	}
	dir, err := os.MkdirTemp("", "golean-copy-buffer-core-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "profiles")
	if err := os.WriteFile(path, []byte(goInput.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_COPY_BUFFER_CORE_INPUT", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_COPY_BUFFER_CORE_INPUT")
	const fixture = "difftest/io/copy-buffer-core/testdata/"
	if err := check.TestInPackage("io", "TestGoLeanCopyBufferCore", fixture+"export_test.go", fixture+"probe_test.go"); err != nil {
		return err
	}
	fmt.Printf("%d private copyBuffer profiles matched in Go and Lean\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
