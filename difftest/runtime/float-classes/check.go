package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Word uint64
	Want string
}

func main() {
	file, err := os.CreateTemp("", "golean-runtime-float-classes-*.gob")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	encoder := gob.NewEncoder(writer)
	compare := func(label string, words []uint64) {
		var input bytes.Buffer
		wants := make([]string, len(words))
		for i, word := range words {
			magnitude := word & 0x7fffffffffffffff
			const infinity = uint64(0x7ff0000000000000)
			wants[i] = fmt.Sprintf("%t|%t|%t", magnitude > infinity, magnitude < infinity, magnitude == infinity)
			must(encoder.Encode(fixture{word, wants[i]}))
			fmt.Fprintln(&input, word)
		}
		for i, got := range check.LeanRows("godiff-runtime-float-classes", len(words), &input) {
			if got != wants[i] {
				log.Fatalf("%s %016x: Lean = %q, want %q", label, words[i], got, wants[i])
			}
		}
		fmt.Printf("%s: %d Lean binary64 words match the encoding oracle\n", label, len(words))
	}
	var fixed []uint64
	for exponent := range uint64(2048) {
		for _, fraction := range []uint64{0, 1, 1<<51 - 1, 1 << 51, 1<<52 - 1} {
			for sign := range uint64(2) {
				fixed = append(fixed, sign<<63|exponent<<52|fraction)
			}
		}
	}
	compare("all exponents and fraction boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		words := make([]uint64, 20_000)
		for i := range words {
			words[i] = rng.Uint64()
			if i%3 == 0 {
				words[i] |= 0x7ff0000000000000
			}
		}
		compare(fmt.Sprintf("seed=%d", seed), words)
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_RUNTIME_FLOAT_CLASSES", file.Name()))
	const data = "difftest/runtime/float-classes/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanFloatClasses", data+"export_test.go", data+"classes_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
