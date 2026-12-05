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
	add := func(key int64, hash uint64, parent, children int) {
		fmt.Fprintf(&input, "%d %d %d %d\n", key, hash, parent, children)
		count++
	}
	for parent := range 2 {
		for _, mask := range []int{0, 1, 2, 256, 32768, 65535} {
			for _, hash := range []uint64{0, 1, 1 << 63, ^uint64(0)} {
				add(-1, hash, parent, mask)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			mask := random.IntN(65536)
			if random.IntN(4) == 0 {
				mask = 0
			}
			add(int64(random.Uint64()), random.Uint64(), random.IntN(2), mask)
		}
	}
	output := check.LeanRows("godiff-unique-nodes", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-unique-nodes-*")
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
	if err := os.Setenv("GOLEAN_UNIQUE_NODES_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/unique/nodes/testdata/nodes_test.go"
	if err := check.TestInPackage("unique", "TestGoLeanUniqueNodes", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched unique node helpers on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
