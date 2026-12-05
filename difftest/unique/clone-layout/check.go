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
	add := func(kind, m, n, base, prior int) {
		fmt.Fprintf(&input, "%d %d %d %d %d\n", kind, m, n, base, prior)
		count++
	}
	for kind := range 5 {
		for m := range 5 {
			for n := range 5 {
				for _, base := range []int{0, 1, 7, 8, 15} {
					add(kind, m, n, base, 123)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			add(random.IntN(5), random.IntN(5), random.IntN(5), random.IntN(1024), random.IntN(1024))
		}
	}
	output := check.LeanRows("godiff-unique-clone-layout", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-unique-clone-layout-*")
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
	if err := os.Setenv("GOLEAN_UNIQUE_CLONE_LAYOUT_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/unique/clone-layout/testdata/clone_layout_test.go"
	if err := check.TestInPackage("unique", "TestGoLeanUniqueCloneLayout", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched unique clone layouts on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
