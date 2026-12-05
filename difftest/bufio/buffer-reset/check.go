package main

import (
	"bytes"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input bytes.Buffer
	var expected []string
	appendCase := func(nilRecv, size, r, w, n, hasErr, lastByte, lastRune, target, privateSize int) {
		fmt.Fprintln(&input, nilRecv, size, r, w, n, hasErr, lastByte, lastRune, target, privateSize)
		rd, direct, wr := "panic", "panic", "panic"
		readerCount, writerCount, available := "panic", "panic", "panic"
		if nilRecv == 0 {
			direct = fmt.Sprintf("%d 0 0 %d 0 -1 -1", privateSize, target)
			if target == 3 {
				rd = fmt.Sprintf("%d %d %d 2 %d %d %d", size, r, w, hasErr, lastByte, lastRune)
				wr = fmt.Sprintf("%d %d 2 %d", size, n, hasErr)
			} else {
				resetSize := size
				if size < 0 {
					resetSize = 4096
				}
				rd = fmt.Sprintf("%d 0 0 %d 0 -1 -1", resetSize, target)
				wr = fmt.Sprintf("%d 0 %d 0", resetSize, target)
			}
			readerCount = strconv.Itoa(w - r)
			writerCount = strconv.Itoa(n)
			available = strconv.Itoa(max(0, size) - n)
		} else if target == 3 {
			rd, wr = "nil", "nil"
		}
		expected = append(expected, fmt.Sprintf("%s | %s | %s | %s | %s | %s", rd, direct, wr, readerCount, writerCount, available))
	}
	for _, size := range []int{-1, 0, 1, 16, 4096} {
		for _, privateSize := range []int{-1, 0, 16, 4096} {
			for target := range 4 {
				for nilRecv := range 2 {
					appendCase(nilRecv, size, min(1, max(0, size)), max(0, size), max(0, size), 1, 255, 4, target, privateSize)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			size := random.IntN(129) - 1
			w := random.IntN(max(0, size) + 1)
			appendCase(random.IntN(8)/7, size, random.IntN(w+1), w, random.IntN(max(0, size)+1),
				random.IntN(2), random.IntN(257)-1, random.IntN(6)-1, random.IntN(4), random.IntN(129)-1)
		}
	}
	for i, got := range check.LeanRows("godiff-bufio-buffer-reset", len(expected), bytes.NewReader(input.Bytes())) {
		if got != expected[i] {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	tmp, err := os.MkdirTemp("", "golean-bufio-reset-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	probe := filepath.Join(tmp, "input")
	var fixtures bytes.Buffer
	for i, row := range bytes.Split(bytes.TrimSuffix(input.Bytes(), []byte("\n")), []byte("\n")) {
		fmt.Fprintf(&fixtures, "%s\t%s\n", row, expected[i])
	}
	if err := os.WriteFile(probe, fixtures.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_BUFIO_RESET_INPUT", probe); err != nil {
		return err
	}
	if err := check.TestInPackage("bufio", "TestGoLeanBufferReset", "difftest/bufio/buffer-reset/testdata/probe_test.go"); err != nil {
		return err
	}
	fmt.Printf("%d deterministic reset and buffer state cases matched\n", len(expected))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
