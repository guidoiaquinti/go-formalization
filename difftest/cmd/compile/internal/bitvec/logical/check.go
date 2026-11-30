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
	N, I, M int32
	A, B, C []uint32
	Want    string
}

func main() {
	file, err := os.CreateTemp("", "golean-compiler-vector-logical-")
	must(err)
	defer os.Remove(file.Name())
	out := bufio.NewWriter(file)
	enc := gob.NewEncoder(out)
	compare := func(label string, cases []fixture) {
		var input bytes.Buffer
		for i := range cases {
			c := &cases[i]
			c.Want = oracle(*c)
			fmt.Fprint(&input, c.N, " ", c.I, " ", c.M)
			for _, words := range [][]uint32{c.A, c.B, c.C} {
				for _, w := range words {
					fmt.Fprint(&input, " ", w)
				}
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-compile-bitvec-logical", len(cases), &input) {
			c := cases[i]
			if got != c.Want {
				log.Fatalf("%s row %d %+v: got %q want %q", label, i, c, got, c.Want)
			}
			must(enc.Encode(c))
		}
		fmt.Printf("%s: %d observations\n", label, len(cases))
	}
	boundary := []int32{0, 1, 2, 31, 32, 33, 63, 64, 65, 95, 96, 97, 128, 129, 255, 256}
	var fixed []fixture
	for _, n := range boundary {
		for _, m := range boundary {
			for _, i := range []int32{0, 1, 31, 32, 63, 64, n, n + 1} {
				fixed = append(fixed, fixture{n, i, m, pattern(n, 32), pattern(n, 64), pattern(m, 5), ""})
				fixed = append(fixed, fixture{n, i, m, pattern(n, 64), pattern(n, 1), pattern(m, 17), ""})
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		words := func(n int32) []uint32 {
			w := make([]uint32, (n+31)/32)
			for i := range w {
				if rng.Intn(3) != 0 {
					w[i] = rng.Uint32()
				}
			}
			if n%32 != 0 {
				w[len(w)-1] &= 1<<(n%32) - 1
			}
			return w
		}
		for k := range 4 {
			rows := make([]fixture, 5000)
			for j := range rows {
				n, m := rng.Int31n(257), rng.Int31n(257)
				rows[j] = fixture{n, rng.Int31n(n + 4), m, words(n), words(n), words(m), ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, k), rows)
		}
	}
	must(out.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_COMPILER_VECTOR_LOGICAL", file.Name()))
	must(check.TestInPackage("cmd/compile/internal/bitvec", "TestGoLeanVectorLogical", "difftest/cmd/compile/internal/bitvec/logical/testdata/logical_test.go"))
}

func pattern(n, stride int32) []uint32 {
	words := make([]uint32, (n+31)/32)
	for i := stride - 1; i < n; i += stride {
		words[i/32] |= 1 << (i % 32)
	}
	return words
}

func oracle(c fixture) string {
	copyWords := append([]uint32(nil), c.A...)
	copy(copyWords, c.C)
	or, and, diff, inv := make([]uint32, len(c.A)), make([]uint32, len(c.A)), make([]uint32, len(c.A)), make([]uint32, len(c.A))
	next := -1
	for i := int32(0); i < c.N; i++ {
		j, k := i/32, i%32
		mask := uint32(1) << k
		a, b := c.A[j]&mask != 0, c.B[j]&mask != 0
		if a || b {
			or[j] += mask
		}
		if a && b {
			and[j] += mask
		}
		if a && !b {
			diff[j] += mask
		}
		if !a {
			inv[j] += mask
		}
		if next < 0 && i >= c.I && a {
			next = int(i)
		}
	}
	return strings.Join([]string{wire(copyWords), wire(or), wire(and), wire(diff), wire(inv), strconv.Itoa(next)}, "|")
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
