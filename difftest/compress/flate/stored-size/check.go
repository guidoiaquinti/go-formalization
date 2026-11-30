package main

import (
	"bufio"
	"bytes"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	// Include nil, every representable LEN field, and the first overflow.
	lengths := make([]int, 0, 65538+60000)
	for length := -1; length <= 1<<16; length++ {
		lengths = append(lengths, length)
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 20_000 {
			lengths = append(lengths, 1<<16+1+random.Intn((1<<20)-(1<<16)))
		}
	}

	var input bytes.Buffer
	for _, length := range lengths {
		fmt.Fprintln(&input, length)
	}
	file, err := os.CreateTemp("", "golean-flate-stored-size")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	oracle := bufio.NewWriter(file)
	for i, got := range check.LeanRows("godiff-flate-stored-size", len(lengths), &input) {
		length := lengths[i]
		// A stored header uses eight bits for the block tag and padding,
		// sixteen each for LEN and NLEN, then eight per payload byte.
		fits := length >= 0 && int(uint16(length)) == length
		bits := 0
		if fits {
			bits = 8 + 16 + 16 + 8*length
		}
		want := fmt.Sprintf("%d %t", bits, fits)
		if got != want {
			log.Fatalf("length %d: Lean got %q, want %q", length, got, want)
		}
		_, err := fmt.Fprintln(oracle, length, want)
		must(err)
	}
	must(oracle.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_FLATE_STORED_SIZE_ROWS", file.Name()))
	must(check.TestInPackage("compress/flate", "TestGoLeanStoredSize",
		"difftest/compress/flate/stored-size/testdata/stored_size_test.go"))
	fmt.Printf("%d rows agree: nil, lengths 0–65536, and 20,000 oversized lengths per seed (17, 2718, 65537)\n", len(lengths))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
