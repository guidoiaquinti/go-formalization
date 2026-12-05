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
	add := func(mode, cursor, unreadable int, buffered, remaining []byte) {
		fmt.Fprintf(&input, "%d %d %d %d", mode, cursor, unreadable, len(buffered))
		for _, data := range [][]byte{buffered, remaining} {
			for _, b := range data {
				fmt.Fprintf(&input, " %d", b)
			}
		}
		input.WriteByte('\n')
		count++
	}
	for mode := range 3 {
		for _, buffered := range [][]byte{nil, {255}, {255, 0}, {255, 1}, {9, 8, 255}} {
			for cursor := 0; cursor <= len(buffered); cursor++ {
				for _, rest := range [][]byte{nil, {0}, {1}, {255, 0}} {
					add(mode, cursor, min(cursor, 2), buffered, rest)
				}
			}
		}
		add(mode, 4095, 2, bytes.Repeat([]byte{255}, 4096), []byte{0, 10})
		add(mode, 4096, 2, make([]byte, 4096), bytes.Repeat([]byte{42}, 4096))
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
			for mode := range 3 {
				add(mode, cursor, unreadable, buffered, remaining)
			}
		}
	}
	output := check.LeanRows("godiff-jpeg-byte-input", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-jpeg-byte-input-*")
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
	if err := os.Setenv("GOLEAN_JPEG_BYTE_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/jpeg/byte-input/testdata/byte_input_test.go"
	if err := check.TestInPackage("image/jpeg", "TestGoLeanJPEGByteInput", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched JPEG byte input on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
