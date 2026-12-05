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
	add := func(seed, a, b, selection int) {
		fmt.Fprintf(&input, "%d %d %d %d\n", seed, a, b, selection)
		count++
	}
	for selection := range 16 {
		for _, a := range []int{0, 1, 16, 32} {
			for _, b := range []int{0, 1, 16, 32} {
				add(255, a, b, selection)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			add(random.IntN(256), random.IntN(33), random.IntN(33), random.IntN(16))
		}
	}
	output := check.LeanRows("godiff-unique-clone", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-unique-clone-*")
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
	if err := os.Setenv("GOLEAN_UNIQUE_CLONE_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/unique/clone/testdata/clone_test.go"
	if err := check.TestInPackage("unique", "TestGoLeanUniqueClone", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched unique string cloning on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
