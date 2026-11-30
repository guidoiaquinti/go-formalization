package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Memory           []byte
	Dst, A, B, Count int
	Want             []byte
}

func makeCase(random *rand.Rand, count, mode int) fixture {
	unit := count + 8
	c := fixture{Memory: make([]byte, 3*unit), Dst: random.Intn(8), A: unit + random.Intn(8), B: 2*unit + random.Intn(8), Count: count}
	_, err := random.Read(c.Memory)
	must(err)
	switch mode {
	case 1:
		c.Dst = c.A
	case 2:
		c.Dst = c.B
	case 3:
		c.B = c.A
	case 4:
		c.Dst, c.B = c.A, c.A
	case 5:
		c.B = c.A - 1 // read-only overlapping sources with a disjoint output
	}
	c.Want = bytes.Clone(c.Memory)
	for i := range count {
		c.Want[c.Dst+i] = c.Memory[c.A+i] ^ c.Memory[c.B+i]
	}
	return c
}

func main() {
	var cases []fixture
	boundary := rand.New(rand.NewSource(1))
	for count := range 273 {
		for mode := range 6 {
			cases = append(cases, makeCase(boundary, count, mode))
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			cases = append(cases, makeCase(random, random.Intn(129), i%6))
		}
	}
	file, err := os.CreateTemp("", "golean-xor-kernel")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for start := 0; start < len(cases); start += 2500 {
		block := cases[start:min(start+2500, len(cases))]
		var input bytes.Buffer
		for _, c := range block {
			fmt.Fprintf(&input, "%d %d %d %d", c.Dst, c.A, c.B, c.Count)
			for _, value := range c.Memory {
				fmt.Fprintf(&input, " %d", value)
			}
			input.WriteByte('\n')
		}
		for i, lean := range check.LeanRows("godiff-crypto-xor-kernel", len(block), &input) {
			c := block[i]
			parts := make([]string, 0, len(c.Want))
			for _, value := range c.Want {
				parts = append(parts, strconv.Itoa(int(value)))
			}
			if want := strings.Join(parts, ","); lean != want {
				log.Fatalf("case %d: Lean got %q, want %q", start+i, lean, want)
			}
			must(encoder.Encode(c))
		}
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_CRYPTO_XOR_KERNEL", file.Name()))
	must(check.TestInPackage("crypto/internal/fips140/subtle", "TestGoLeanXorKernel",
		"difftest/crypto/internal/fips140/subtle/xor-kernel/testdata/xor_kernel_test.go"))
	fmt.Printf("%d XOR kernel cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
