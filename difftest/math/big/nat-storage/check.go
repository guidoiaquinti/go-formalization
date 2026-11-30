package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"math/bits"
	"math/rand"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Backing, Source []uint64
	Length, Request int
	Nil             bool
	Value           uint64
	Want            string
}

func wire(words []uint64) string {
	values := make([]string, len(words))
	for i, word := range words {
		values[i] = strconv.FormatUint(word, 10)
	}
	return strings.Join(values, ",")
}

func oracle(c fixture, width int) string {
	describe := func(n int, written []uint64) string {
		original := slices.Clone(c.Backing)
		after := original
		reused := n <= len(original)
		if !reused {
			extra := 4
			if n == 1 {
				extra = 0
			}
			after = make([]uint64, n+extra)
		}
		copy(after, written)
		return fmt.Sprintf("%d:%t:%t:%s:%s", n, reused && c.Nil, reused, wire(after), wire(original))
	}
	made := "panic:" + wire(c.Backing)
	if c.Request >= 0 {
		made = describe(c.Request, nil)
	}
	scalar := c.Value
	if width == 32 {
		scalar = uint64(uint32(c.Value))
	}
	word, double := []uint64{}, []uint64{}
	if scalar != 0 {
		word = append(word, scalar)
	}
	if width == 32 && c.Value>>32 != 0 {
		double = append(double, scalar, c.Value>>32)
	} else {
		double = word
	}
	logical := c.Backing[:c.Length]
	trim := 0
	for i, v := range logical {
		if v != 0 {
			trim = i + 1
		}
	}
	cmp := 0
	switch {
	case len(logical) < len(c.Source):
		cmp = -1
	case len(logical) > len(c.Source):
		cmp = 1
	default:
		magnitude := func(words []uint64) *big.Int {
			var out big.Int
			for i, word := range words {
				var part big.Int
				out.Add(&out, part.Lsh(part.SetUint64(word), uint(i*width)))
			}
			return &out
		}
		cmp = magnitude(logical).Cmp(magnitude(c.Source))
	}
	return strings.Join([]string{made, describe(len(c.Source), c.Source), describe(len(word), word),
		describe(len(double), double), describe(trim, nil), strconv.Itoa(cmp)}, "|")
}

func main() {
	file, err := os.CreateTemp("", "golean-nat-storage-*")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	writer := bufio.NewWriter(file)
	enc := gob.NewEncoder(writer)
	const mask32 = 1<<32 - 1
	for _, width := range []int{32, 64} {
		compare := func(label string, rows []fixture) {
			var input bytes.Buffer
			for i := range rows {
				c := &rows[i]
				if width == 32 {
					for j := range c.Backing {
						c.Backing[j] &= mask32
					}
					for j := range c.Source {
						c.Source[j] &= mask32
					}
				}
				fmt.Fprintf(&input, "%d %d %d %d %d %d", width, c.Length, len(c.Backing), boolInt(c.Nil), c.Request, c.Value)
				for _, v := range c.Backing {
					fmt.Fprint(&input, " ", v)
				}
				for _, v := range c.Source {
					fmt.Fprint(&input, " ", v)
				}
				fmt.Fprintln(&input)
				c.Want = oracle(*c, width)
			}
			for i, got := range check.LeanRows("godiff-big-nat-storage", len(rows), &input) {
				if got != rows[i].Want {
					log.Fatalf("width %d %s row %d: Lean %q oracle %q", width, label, i, got, rows[i].Want)
				}
				if width == bits.UintSize {
					must(enc.Encode(rows[i]))
				}
			}
			fmt.Printf("width %d %s: %d Lean and independent oracle rows\n", width, label, len(rows))
		}
		var fixed []fixture
		for cap := range 6 {
			for length := 0; length <= cap; length++ {
				for _, request := range []int{-1, 0, 1, cap, cap + 1, 12} {
					for _, value := range []uint64{0, 1, 1<<32 - 1, 1 << 32, 1<<32 + 1, 1 << 63, ^uint64(0)} {
						b := make([]uint64, cap)
						for i := range b {
							if i%3 == 0 {
								b[i] = 77
							}
						}
						fixed = append(fixed, fixture{b, []uint64{value, 0}, length, request, false, value, ""})
						if cap == 0 {
							fixed = append(fixed, fixture{nil, nil, 0, request, true, value, ""})
						}
					}
				}
			}
		}
		compare("fixed", fixed)
		for _, seed := range []int64{17, 2718, 65537} {
			rng := rand.New(rand.NewSource(seed))
			for block := range 4 {
				rows := make([]fixture, 5000)
				for i := range rows {
					b, x := make([]uint64, rng.Intn(17)), make([]uint64, rng.Intn(18))
					for j := range b {
						if rng.Intn(4) != 0 {
							b[j] = rng.Uint64()
						}
					}
					for j := range x {
						if rng.Intn(4) != 0 {
							x[j] = rng.Uint64()
						}
					}
					length := rng.Intn(len(b) + 1)
					if rng.Intn(4) == 0 {
						x = slices.Clone(b[:length])
						if len(x) > 0 && rng.Intn(2) == 0 {
							x[rng.Intn(len(x))] ^= 1
						}
					}
					rows[i] = fixture{b, x, length, rng.Intn(22) - 1, len(b) == 0 && rng.Intn(2) == 0, rng.Uint64(), ""}
				}
				compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
			}
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_NAT_STORAGE_ROWS", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanNatStorage", "difftest/math/big/nat-storage/testdata/storage_test.go"))
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
