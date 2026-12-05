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
	add := func(shape int, a uint32, n, buffered int, data []byte) {
		fmt.Fprintf(&input, "%d %d %d %d", shape, a, n, buffered)
		for _, b := range data {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		count++
	}
	for shape := range 4 {
		for _, data := range [][]byte{nil, {0}, {0, 0}, {0x40, 0}, {255}, {255, 0}, {255, 1}} {
			for _, n := range []int{0, 1, 7, 8, 15, 16} {
				for buffered := 0; buffered <= len(data); buffered++ {
					add(shape, 0, n, buffered, data)
					add(shape, 65535, n, buffered, data)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			data := make([]byte, random.IntN(10))
			for j := range data {
				data[j] = []byte{0, 255, byte(random.Uint32())}[random.IntN(3)]
			}
			add(random.IntN(4), random.Uint32(), random.IntN(17), random.IntN(len(data)+1), data)
		}
	}
	output := check.LeanRows("godiff-jpeg-decode-huffman", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-jpeg-decode-huffman-*")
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
	if err := os.Setenv("GOLEAN_JPEG_DECODE_HUFFMAN_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/jpeg/decode-huffman/testdata/decode_huffman_test.go"
	if err := check.TestInPackage("image/jpeg", "TestGoLeanJPEGDecodeHuffman", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched JPEG Huffman decoding on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
