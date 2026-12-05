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
	add := func(n, live, pattern, key, weak int, hash uint64, depth, present int) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d\n", n, live, pattern, key, weak, hash, depth, present)
		count++
	}
	for n := range 6 {
		for live := range 1 << n {
			for _, depth := range []int{0, 7, 15} {
				for present := range 2 {
					add(n, live, 3, 1, n, 0xfedcba9876543210, depth, present)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			n := random.IntN(10)
			add(n, random.IntN(1<<n), random.IntN(7), random.IntN(7), random.IntN(n+2),
				random.Uint64(), random.IntN(16), random.IntN(2))
		}
	}
	output := check.LeanRows("godiff-unique-collision-chain", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-unique-collision-chain-*")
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
	if err := os.Setenv("GOLEAN_UNIQUE_COLLISION_CHAIN_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/unique/collision-chain/testdata/collision_chain_test.go"
	if err := check.TestInPackage("unique", "TestGoLeanUniqueCollisionChain", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched unique collision chains on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
