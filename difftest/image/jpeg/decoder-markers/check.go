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
	add := func(mode, request, flags int, data []byte) {
		fmt.Fprintf(&input, "%d %d %d", mode, request, flags)
		for _, b := range data {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		count++
	}
	for mode := range 3 {
		for request := range 16 {
			for _, data := range [][]byte{nil, {255, 0}, []byte("JFIF\x00"), []byte("Adobe000000\x00")} {
				add(mode, request, 3, data)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			data := make([]byte, random.IntN(21))
			for i := range data {
				data[i] = byte(random.Uint32())
			}
			switch random.IntN(4) {
			case 0:
				copy(data, "JFIF\x00")
			case 1:
				copy(data, "Adobe")
			}
			request, flags := random.IntN(21), random.IntN(4)
			for mode := range 3 {
				add(mode, request, flags, data)
			}
		}
	}
	output := check.LeanRows("godiff-jpeg-decoder-markers", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-jpeg-decoder-markers-*")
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
	if err := os.Setenv("GOLEAN_JPEG_DECODER_MARKER_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/jpeg/decoder-markers/testdata/decoder_markers_test.go"
	if err := check.TestInPackage("image/jpeg", "TestGoLeanJPEGDecoderMarkers", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched JPEG decoder markers on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
