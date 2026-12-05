package main

import (
	"bytes"
	"fmt"
	"log"
	"math/rand/v2"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input bytes.Buffer
	count := 0
	add := func(maximum int, src, dst []byte) {
		fmt.Fprintf(&input, "%d %d", maximum, len(src))
		for _, data := range [][]byte{src, dst} {
			for _, b := range data {
				fmt.Fprintf(&input, " %d", b)
			}
		}
		input.WriteByte('\n')
		count++
	}
	patterns := [][]byte{nil, {0}, {255, 0}, []byte("界😀"), {0xe2, 0x82}, []byte("abc")}
	widths := []int{-1 << 31, -1, 0, 1, 1<<30 - 1, 1 << 30, 1<<30 + 1, 1<<31 - 1}
	for _, width := range widths {
		for _, src := range patterns {
			for _, dst := range patterns {
				add(width, src, dst)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			src := make([]byte, random.IntN(21))
			dst := make([]byte, random.IntN(21))
			for _, data := range [][]byte{src, dst} {
				for i := range data {
					data[i] = byte(random.Uint32())
				}
			}
			width := int(random.Uint64())
			if random.IntN(2) == 0 {
				width = widths[random.IntN(len(widths))]
			}
			add(width, src, dst)
		}
	}
	output := check.LeanRows("godiff-fmt-scanner-read", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-scanner-read-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	for i, row := range bytes.Split(bytes.TrimSuffix(input.Bytes(), []byte("\n")), []byte("\n")) {
		if _, err := fmt.Fprintf(file, "%s|%s\n", row, output[i]); err != nil {
			file.Close()
			return err
		}
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_FMT_SCANNER_READ_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/scanner-read/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtScannerRead", dir+"export_test.go", dir+"read_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt scanner reads and width on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
