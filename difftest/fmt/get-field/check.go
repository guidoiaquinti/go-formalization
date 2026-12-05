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
	add := func(index, addressable int, value int64) {
		fmt.Fprintf(&input, "%d %d %d\n", index, addressable, value)
		count++
	}
	for index := -1; index <= 8; index++ {
		for addressable := range 2 {
			for _, value := range []int64{-1 << 31, -1, 0, 1, 1<<31 - 1} {
				add(index, addressable, value)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			add(random.IntN(10)-1, random.IntN(2), int64(int(random.Uint64())))
		}
	}
	output := check.LeanRows("godiff-fmt-get-field", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-get-field-*")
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
	if err := os.Setenv("GOLEAN_FMT_GET_FIELD_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/get-field/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtGetField", dir+"export_test.go", dir+"field_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt struct field selection on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
