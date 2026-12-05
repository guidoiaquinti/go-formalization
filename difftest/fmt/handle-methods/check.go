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
	add := func(kind int, verb rune, flags int) {
		fmt.Fprintf(&input, "%d %d %d\n", kind, verb, flags)
		count++
	}
	verbs := []rune("wvsxXqdbTU界😀")
	for kind := range 6 {
		for _, verb := range verbs {
			for flags := range 8 {
				add(kind, verb, flags)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			verb := rune(random.IntN(0x110000))
			if 0xd800 <= verb && verb <= 0xdfff {
				verb = '\uFFFD'
			}
			if random.IntN(2) == 0 {
				verb = verbs[random.IntN(len(verbs))]
			}
			add(random.IntN(6), verb, random.IntN(8))
		}
	}
	output := check.LeanRows("godiff-fmt-handle-methods", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-handle-methods-*")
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
	if err := os.Setenv("GOLEAN_FMT_HANDLE_METHODS_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/handle-methods/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtHandleMethods", dir+"export_test.go", dir+"methods_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt method dispatch on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
