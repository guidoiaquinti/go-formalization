package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Size, Index int32
	A, B        []uint32
	Want        string
}

func pack(bits []bool) []uint32 {
	words := make([]uint32, (len(bits)+31)/32)
	for i, on := range bits {
		if on {
			words[i/32] += uint32(1) << (i % 32)
		}
	}
	return words
}

func wire(words []uint32) string {
	out := make([]string, len(words))
	for i, word := range words {
		out[i] = strconv.FormatUint(uint64(word), 10)
	}
	return strings.Join(out, ",")
}

func oracle(size, index int32, a, b []bool) string {
	var text strings.Builder
	text.WriteString("#*")
	count := 0
	for _, on := range a {
		ch := byte('0')
		if on {
			ch = '1'
			count++
		}
		text.WriteByte(ch)
	}
	get, set, unset := "-", "-", "-"
	if size > 0 {
		get = strconv.FormatBool(a[index])
		mut := slices.Clone(a)
		mut[index] = true
		set = wire(pack(mut))
		mut[index] = false
		unset = wire(pack(mut))
	}
	return fmt.Sprintf("%t|%s|%s|%s|%t|%d|%s|%s", slices.Equal(a, b), get, set, unset, count == 0, count,
		text.String(), wire(pack(make([]bool, size))))
}

func main() {
	file, err := os.CreateTemp("", "golean-compiler-bitvec-*")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	writer := bufio.NewWriter(file)
	enc := gob.NewEncoder(writer)
	row := func(a, b []bool, index int32) fixture {
		size := int32(len(a))
		return fixture{size, index, pack(a), pack(b), oracle(size, index, a, b)}
	}
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			fmt.Fprintf(&input, "%d %d", c.Size, c.Index)
			for _, word := range c.A {
				fmt.Fprint(&input, " ", word)
			}
			for _, word := range c.B {
				fmt.Fprint(&input, " ", word)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-compile-bitvec-operations", len(rows), &input) {
			if got != rows[i].Want {
				log.Fatalf("%s row %d: Lean %q, logical oracle %q", label, i, got, rows[i].Want)
			}
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lean rows matched logical oracle\n", label, len(rows))
	}
	var edges []fixture
	for size := range 6 {
		for x := range 1 << size {
			for y := range 1 << size {
				a, b := make([]bool, size), make([]bool, size)
				for i := range a {
					a[i] = x>>i&1 != 0
					b[i] = y>>i&1 != 0
				}
				for i := range max(1, size) {
					edges = append(edges, row(a, b, int32(i)))
				}
			}
		}
	}
	for _, size := range []int{31, 32, 33, 63, 64, 65, 95, 96, 97} {
		for _, ix := range []int{0, 30, 31, 32, 33, 62, 63, 64, 65, 94, 95, 96} {
			if ix >= size {
				continue
			}
			for pattern := range 4 {
				a, b := make([]bool, size), make([]bool, size)
				for i := range a {
					a[i] = pattern == 1 || pattern == 2 && i == ix || pattern == 3 && i%2 == 1
					b[i] = a[i]
				}
				edges = append(edges, row(a, b, int32(ix)))
				b[ix] = !b[ix]
				edges = append(edges, row(a, b, int32(ix)))
			}
		}
	}
	compare("exhaustive small vectors and fixed boundaries", edges)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				size := rng.Intn(257)
				a, b := make([]bool, size), make([]bool, size)
				for j := range a {
					a[j] = rng.Intn(2) == 1
					b[j] = rng.Intn(2) == 1
				}
				index := rng.Intn(max(1, size))
				switch i % 4 {
				case 0:
					copy(b, a)
				case 1:
					copy(b, a)
					if size > 0 {
						b[index] = !b[index]
					}
				case 2:
					clear(a)
				}
				rows[i] = row(a, b, int32(index))
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_COMPILER_BITVEC_ROWS", file.Name()))
	must(check.TestInPackage("cmd/compile/internal/bitvec", "TestGoLeanBitVecOperations", "difftest/cmd/compile/internal/bitvec/operations/testdata/ops_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
