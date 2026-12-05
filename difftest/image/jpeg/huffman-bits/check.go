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
	add := func(mode, request, n int, a, mask uint32, cursor, unreadable int, buffered, remaining []byte) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d", mode, request, a, n, mask, cursor, unreadable, len(buffered))
		for _, data := range [][]byte{buffered, remaining} {
			for _, b := range data {
				fmt.Fprintf(&input, " %d", b)
			}
		}
		input.WriteByte('\n')
		count++
	}
	for mode := range 4 {
		for _, data := range [][]byte{nil, {0}, {255}, {255, 0}, {255, 1}, {0, 255}} {
			for _, request := range []int{0, 1, 8, 9, 15} {
				add(mode, request, 0, 0, 0, 0, 0, data, nil)
				add(mode, request, 1, 0, 1, 0, 0, nil, data)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			buffered := make([]byte, random.IntN(10))
			remaining := make([]byte, random.IntN(10))
			for _, data := range [][]byte{buffered, remaining} {
				for i := range data {
					data[i] = []byte{0, 255, byte(random.Uint32())}[random.IntN(3)]
				}
			}
			cursor := random.IntN(len(buffered) + 1)
			unreadable := random.IntN(min(cursor, 2) + 1)
			request, n := random.IntN(16), random.IntN(16)
			a, mask := random.Uint32(), random.Uint32()
			for mode := range 4 {
				add(mode, request, n, a, mask, cursor, unreadable, buffered, remaining)
			}
		}
	}
	output := check.LeanRows("godiff-jpeg-huffman-bits", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-jpeg-huffman-bits-*")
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
	if err := os.Setenv("GOLEAN_JPEG_HUFFMAN_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/jpeg/huffman-bits/testdata/huffman_bits_test.go"
	if err := check.TestInPackage("image/jpeg", "TestGoLeanJPEGHuffmanBits", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched JPEG Huffman bits on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
