package main

import (
	"bytes"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input bytes.Buffer
	count := 0
	add := func(word, imag uint64, size int, verb rune, width, prec, flags int) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d\n", word, imag, size, verb, width, prec, flags)
		count++
	}
	verbs := []rune("bfgGeExXvFz")
	words := []uint64{0, 1 << 63, 1, math.Float64bits(1.25), math.Float64bits(-10.5),
		0x7ff0000000000000, 0xfff0000000000000, 0x7ff8000000000001}
	for _, size := range []int{32, 64} {
		for _, verb := range verbs {
			for flags := range 128 {
				for i, word := range words {
					add(word, words[(i+3)%len(words)], size, verb, 20, 4, flags)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			size := 32 + 32*random.IntN(2)
			word, imag := random.Uint64(), random.Uint64()
			if size == 32 {
				word = math.Float64bits(float64(math.Float32frombits(random.Uint32())))
				imag = math.Float64bits(float64(math.Float32frombits(random.Uint32())))
			}
			add(word, imag, size, verbs[random.IntN(len(verbs))], random.IntN(36), random.IntN(12), random.IntN(128))
		}
	}
	output := check.LeanRows("godiff-fmt-float-format", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-float-format-*")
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
	if err := os.Setenv("GOLEAN_FMT_FLOAT_FORMAT_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/float-format/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtFloatFormat", dir+"export_test.go", dir+"float_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt float formatting on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
