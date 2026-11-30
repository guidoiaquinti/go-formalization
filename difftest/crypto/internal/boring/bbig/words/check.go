package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Nil, Negative bool
	Words         []uint64
	Want          string
}

func main() {
	cases := []fixture{{Nil: true}, {}, {Negative: true}, {Words: []uint64{0}}, {Words: []uint64{0, 0}},
		{Negative: true, Words: []uint64{0, 1, 0, 0}}, {Words: []uint64{^uint64(0), 1 << 63, 0, 3, 0}}}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			limbs := make([]uint64, random.Intn(16))
			for j := range limbs {
				if random.Intn(4) != 0 {
					limbs[j] = random.Uint64()
				}
			}
			cases = append(cases, fixture{Nil: i%97 == 0, Negative: i%2 == 0, Words: limbs})
		}
	}
	var input bytes.Buffer
	for _, c := range cases {
		if c.Nil {
			input.WriteByte('1')
		} else {
			input.WriteByte('0')
		}
		for _, word := range c.Words {
			fmt.Fprintf(&input, " %d", word)
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-boring-big-words")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-boring-big-words", len(cases), &input) {
		c := cases[i]
		c.Want = lean
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_BORING_BIG_WORDS", file.Name()))
	must(check.TestInPackage("crypto/internal/boring/bbig", "TestGoLeanBigWords",
		"difftest/crypto/internal/boring/bbig/words/testdata/words_test.go"))
	fmt.Printf("%d big word conversion cases agree, including seven boundaries and seeds 17, 2718, 65537\n", len(cases))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
