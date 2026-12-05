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
	add := func(length, previous int, data []byte) {
		fmt.Fprintf(&input, "%d %d", length, previous)
		for _, b := range data {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		count++
	}
	makeHeader := func(n int) []byte {
		data := []byte{8, 0, 17, 0, 19, byte(n)}
		for j := range n {
			data = append(data, byte(j+1), 17, byte(j))
		}
		return data
	}
	for _, n := range []int{1, 3, 4} {
		data := makeHeader(n)
		for length := 0; length <= len(data)+1; length++ {
			add(length, 0, data)
			add(length, n, data)
		}
		for cut := 0; cut <= len(data); cut++ {
			add(len(data), 0, data[:cut])
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			n := []int{1, 3, 4}[random.IntN(3)]
			data := makeHeader(n)
			for j := 1; j <= 4; j++ {
				data[j] = byte(random.Uint32())
			}
			for j := range n {
				data[7+3*j] = []byte{17, 18, 33, 34, 65, 68}[random.IntN(6)]
			}
			if n == 4 {
				data[7], data[10], data[13], data[16] = 17, 17, 17, 17
				if random.IntN(2) == 1 {
					data[7], data[16] = 34, 34
				}
			}
			length, previous := len(data), 0
			switch random.IntN(6) {
			case 0:
				data[random.IntN(len(data))] = byte(random.Uint32())
			case 1:
				data = data[:random.IntN(len(data)+1)]
			case 2:
				length = random.IntN(20)
			case 3:
				previous = random.IntN(2)
			}
			add(length, previous, data)
		}
	}
	output := check.LeanRows("godiff-jpeg-frame-header", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-jpeg-frame-header-*")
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
	if err := os.Setenv("GOLEAN_JPEG_FRAME_HEADER_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/jpeg/frame-header/testdata/frame_header_test.go"
	if err := check.TestInPackage("image/jpeg", "TestGoLeanJPEGFrameHeader", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched JPEG frame header parsing on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
