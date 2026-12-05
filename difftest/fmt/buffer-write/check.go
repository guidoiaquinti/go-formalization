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
	add := func(r rune, b byte, dst, data []byte, reserve int) {
		fmt.Fprintf(&input, "%d %d %d %d", r, b, len(dst), reserve)
		for _, chunk := range [][]byte{dst, data} {
			for _, value := range chunk {
				fmt.Fprintf(&input, " %d", value)
			}
		}
		input.WriteByte('\n')
		count++
	}
	patterns := [][]byte{nil, {0, 0xff}, []byte("界😀")}
	for _, r := range []rune{-1 << 31, -1, 0, 0x7f, 0x80, 0x7ff, 0x800,
		0xd7ff, 0xd800, 0xdfff, 0xe000, 0xfffd, 0xffff, 0x10000, 0x10ffff, 0x110000, 1<<31 - 1} {
		for b := range 256 {
			for _, dst := range patterns {
				for _, data := range patterns {
					for _, reserve := range []int{0, 12} {
						add(r, byte(b), dst, data, reserve)
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			dst := make([]byte, random.IntN(21))
			data := make([]byte, random.IntN(21))
			for _, chunk := range [][]byte{dst, data} {
				for i := range chunk {
					chunk[i] = byte(random.Uint32())
				}
			}
			r := rune(random.Uint32())
			if random.IntN(2) == 0 {
				r = rune(random.IntN(0x110000))
			}
			add(r, byte(random.Uint32()), dst, data, random.IntN(32))
		}
	}
	output := check.LeanRows("godiff-fmt-buffer-write", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-buffer-write-*")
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
	if err := os.Setenv("GOLEAN_FMT_BUFFER_WRITE_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/buffer-write/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtBufferWrite", dir+"export_test.go", dir+"write_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt buffer writes on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
