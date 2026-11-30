package main

import (
	"bufio"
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
	N, Count, Take int
	Words          []uint32
	Want           string
}

func main() {
	file, err := os.CreateTemp("", "golean-compiler-vector-allocation-")
	must(err)
	defer os.Remove(file.Name())
	out := bufio.NewWriter(file)
	enc := gob.NewEncoder(out)
	r := rand.New(rand.NewSource(31))
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for i := range rows {
			c := &rows[i]
			words := slots(c.N)
			c.Words = make([]uint32, c.Count*words)
			for j := range c.Words {
				c.Words[j] = r.Uint32()
			}
			c.Want = oracle(*c, words)
			fmt.Fprint(&input, c.N, " ", c.Count, " ", c.Take)
			for _, w := range c.Words {
				fmt.Fprint(&input, " ", w)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-compile-bitvec-construct", len(rows), &input) {
			c := rows[i]
			if got != c.Want {
				log.Fatalf("%s row %d %+v: got %q expected %q", label, i, c, got, c.Want)
			}
			must(enc.Encode(c))
		}
		fmt.Printf("%s: %d allocation observations\n", label, len(rows))
	}
	fixed := []fixture{{N: 0, Count: 0, Take: 3}}
	for _, n := range []int{0, 1, 2, 30, 31, 32, 33, 34, 63, 64, 65, 95, 96, 97, 127, 128, 129, 255, 256, 257} {
		for c := range 9 {
			for t := 0; t <= c; t++ {
				fixed = append(fixed, fixture{N: n, Count: c, Take: t})
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r = rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				n, c := r.Intn(258), r.Intn(9)
				rows[i] = fixture{N: n, Count: c, Take: r.Intn(c + 1)}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(out.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_COMPILER_VECTOR_CONSTRUCT", file.Name()))
	must(check.TestInPackage("cmd/compile/internal/bitvec", "TestGoLeanVectorConstruct", "difftest/cmd/compile/internal/bitvec/construct/testdata/construct_test.go"))
}

func slots(n int) int {
	words := 0
	for start := 0; start < n; start += 32 {
		words++
	}
	return words
}

func oracle(c fixture, slots int) string {
	newVec := fmt.Sprintf("%d:%d:%s", c.N, slots, wire(make([]uint32, slots)))
	bulk := fmt.Sprintf("%d:%d:%d:%s", c.N, slots, len(c.Words), wire(make([]uint32, len(c.Words))))
	steps := make([]string, c.Take)
	for i := range steps {
		start := i * slots
		steps[i] = fmt.Sprintf("%d:%d:%s", c.N, len(c.Words)-start, wire(c.Words[start:start+slots]))
	}
	return strings.Join([]string{newVec, bulk, strings.Join(steps, "/"), wire(c.Words[c.Take*slots:])}, "|")
}

func wire(values []uint32) string {
	out := make([]string, len(values))
	for i, v := range values {
		out[i] = strconv.FormatUint(uint64(v), 10)
	}
	return strings.Join(out, ",")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
