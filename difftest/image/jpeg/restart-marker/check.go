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
	add := func(expected, first, second, buffered int, data []byte) {
		fmt.Fprintf(&input, "%d %d %d %d", expected, first, second, buffered)
		for _, b := range data {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		count++
	}
	for expected := 208; expected <= 215; expected++ {
		for _, first := range []int{0, 1, 255} {
			for _, second := range []int{0, 1, 255, expected, 217} {
				for _, data := range [][]byte{nil, {255}, {0, 255}, {255, byte(expected)}, {0, 255, byte(expected)}} {
					for buffered := 0; buffered <= len(data); buffered++ {
						add(expected, first, second, buffered, data)
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			expected := 208 + random.IntN(8)
			next := func() byte {
				return []byte{0, 255, byte(expected), byte(random.Uint32())}[random.IntN(4)]
			}
			data := make([]byte, random.IntN(20))
			for j := range data {
				data[j] = next()
			}
			add(expected, int(next()), int(next()), random.IntN(len(data)+1), data)
		}
	}
	output := check.LeanRows("godiff-jpeg-restart-marker", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-jpeg-restart-marker-*")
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
	if err := os.Setenv("GOLEAN_JPEG_RESTART_MARKER_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/jpeg/restart-marker/testdata/restart_marker_test.go"
	if err := check.TestInPackage("image/jpeg", "TestGoLeanJPEGRestartMarker", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched JPEG restart marker handling on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
