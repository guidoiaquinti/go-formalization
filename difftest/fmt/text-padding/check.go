package main

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"log"
	"math/rand/v2"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input bytes.Buffer
	count := 0
	var inputs []string
	add := func(width, prec, flags, capacity, n int, data []byte) {
		prefix := fmt.Sprintf("%d %d %d %d %d", width, prec, flags, capacity, n)
		fmt.Fprint(&input, prefix)
		for _, b := range data {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		inputs = append(inputs, prefix+" "+hex.EncodeToString(data))
		count++
	}
	for flags := range 16 {
		for _, width := range []int{-1, 0, 1, 7, 30} {
			for _, prec := range []int{-1, 0, 1, 3} {
				for _, data := range [][]byte{nil, []byte("a"), []byte("界😀"), []byte("ab"), {255, 0, 128}, {0xe2, 0x82}} {
					add(width, prec, flags, 4, width, data)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		chunks := [][]byte{[]byte("a"), []byte("界"), []byte("😀"), []byte("é"), {255}, {0}, {0x80}, {0xe2, 0x82}}
		for range 20000 {
			var data []byte
			for range random.IntN(10) {
				if random.IntN(5) == 0 {
					data = append(data, byte(random.Uint32()))
				} else {
					data = append(data, chunks[random.IntN(len(chunks))]...)
				}
			}
			add(random.IntN(45)-5, random.IntN(16)-2, random.IntN(16),
				1+random.IntN(30), random.IntN(36)-5, data)
		}
	}
	output := check.LeanRows("godiff-fmt-text-padding", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-text-padding-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	for i, row := range inputs {
		if _, err := fmt.Fprintf(file, "%s|%s\n", row, output[i]); err != nil {
			file.Close()
			return err
		}
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_FMT_TEXT_PADDING_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/text-padding/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtTextPadding", dir+"export_test.go", dir+"padding_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt text padding on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
