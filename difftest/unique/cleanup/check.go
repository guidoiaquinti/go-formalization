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
	add := func(n, live int, hash uint64, depth, keep, probe int) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d\n", n, live, hash, depth, keep, probe)
		count++
	}
	for n := range 5 {
		for live := range 1 << n {
			for _, depth := range []int{0, 1, 7, 15} {
				for _, keep := range []int{0, depth, 16} {
					for probe := range 2 {
						add(n, live, 0xfedcba9876543210, depth, keep, probe)
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			n, depth := random.IntN(10), random.IntN(16)
			add(n, random.IntN(1<<n), random.Uint64(), depth, random.IntN(depth+2), random.IntN(2))
		}
	}
	output := check.LeanRows("godiff-unique-cleanup", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-unique-cleanup-*")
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
	if err := os.Setenv("GOLEAN_UNIQUE_CLEANUP_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/unique/cleanup/testdata/cleanup_test.go"
	if err := check.TestInPackage("unique", "TestGoLeanUniqueCleanup", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched unique cleanup on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
