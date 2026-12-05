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
	add := func(kind, value int, verb rune, flags int) {
		fmt.Fprintf(&input, "%d %d %d %d\n", kind, value, verb, flags)
		count++
	}
	for kind := range 11 {
		for _, value := range []int{0, 1, 127, 128, 255, 256, 65535} {
			for flags := range 4 {
				add(kind, value, 'v', flags)
			}
			if kind == 10 {
				for _, verb := range "sqxX" {
					add(kind, value, verb, 0)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			kind, verb, flags := random.IntN(11), 'v', random.IntN(4)
			if kind == 10 && random.IntN(2) == 0 {
				verb, flags = []rune("sqxX")[random.IntN(4)], 0
			}
			add(kind, random.IntN(1<<24), verb, flags)
		}
	}
	output := check.LeanRows("godiff-fmt-print-value", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-print-value-*")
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
	if err := os.Setenv("GOLEAN_FMT_PRINT_VALUE_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/print-value/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtPrintValue", dir+"export_test.go", dir+"value_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt reflected value formatting on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
