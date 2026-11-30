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

const radix = uint64(1) << 32

func expected(word uint64) string {
	head, tail := word/radix, word%radix
	if tail == radix-1 {
		return fmt.Sprintf("fatal %d 0", (head+1)%radix)
	}
	return fmt.Sprintf("returned %d", head*radix+tail+1)
}

func main() {
	file, err := os.CreateTemp("", "golean-inc-tail-*.gob")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	enc := gob.NewEncoder(writer)
	compare := func(label string, words []uint64) {
		var input bytes.Buffer
		wants := make([]string, len(words))
		for i, word := range words {
			wants[i] = expected(word)
			must(enc.Encode(fixture{word, wants[i]}))
			fmt.Fprintln(&input, word)
		}
		for i, got := range check.LeanRows("godiff-runtime-inc-tail", len(words), &input) {
			if got != wants[i] {
				log.Fatalf("%s %016x: Lean = %q, want %q", label, words[i], got, wants[i])
			}
		}
		fmt.Printf("%s: %d matching Lean rows\n", label, len(words))
	}
	var fixed []uint64
	for _, head := range []uint64{0, 1, 0x7fffffff, 0x80000000, radix - 2, radix - 1} {
		for _, tail := range []uint64{0, 1, 0x7fffffff, 0x80000000, radix - 2, radix - 1} {
			fixed = append(fixed, head*radix+tail)
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		words := make([]uint64, 20_000)
		for i := range words {
			words[i] = rng.Uint64()
			if words[i]%radix == radix-1 {
				words[i]--
			}
		}
		compare(fmt.Sprintf("seed=%d", seed), words)
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_INC_TAIL_ROWS", file.Name()))
	const data = "difftest/runtime/inc-tail/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanIncTail", data+"export_test.go", data+"inc_tail_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
