package main

import (
	"bytes"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input bytes.Buffer
	count := 0
	add := func(kind int, verb rune, word uint64, sharp int) {
		fmt.Fprintf(&input, "%d %d %d %d %d\n", kind, verb, word, sharp, strconv.IntSize)
		count++
	}
	verbs := []rune("Tv")
	for kind := range 20 {
		for _, verb := range verbs {
			for _, word := range []uint64{0, 1, 0x7ff0000000000000, ^uint64(0)} {
				for sharp := range 2 {
					if verb == 'T' && sharp != 0 {
						continue
					}
					add(kind, verb, word, sharp)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			kind := random.IntN(20)
			verb, sharp := 'v', random.IntN(2)
			switch {
			case random.IntN(4) == 0:
				verb, sharp = 'T', 0
			case kind >= 2 && kind <= 12 && random.IntN(2) == 0:
				verb, sharp = []rune("dboxXUcq")[random.IntN(8)], 0
			case kind >= 13 && kind <= 16 && random.IntN(2) == 0:
				verb, sharp = []rune("bfgGeExX")[random.IntN(8)], 0
			case (kind == 18 || kind == 19) && random.IntN(2) == 0:
				verb, sharp = 'p', 0
			case kind == 17 && random.IntN(2) == 0:
				verb, sharp = []rune("sqxX")[random.IntN(4)], 0
			}
			add(kind, verb, random.Uint64(), sharp)
		}
	}
	output := check.LeanRows("godiff-fmt-print-arg", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-print-arg-*")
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
	if err := os.Setenv("GOLEAN_FMT_PRINT_ARG_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/print-arg/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtPrintArg", dir+"export_test.go", dir+"arg_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt argument dispatch on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
