package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	N      int
	X, Y   string
	Scalar uint64
	Want   string
}

// Encode the literal test words in low-word-first order for the shared protocol.
func vector(words ...uint64) string {
	var encoded strings.Builder
	for i := len(words) - 1; i >= 0; i-- {
		fmt.Fprintf(&encoded, "%0*x", strconv.IntSize/4, words[i])
	}
	value, ok := new(big.Int).SetString(encoded.String(), 16)
	if !ok {
		log.Fatal("invalid literal vector")
	}
	return value.String()
}

func pair(carry uint64, words ...uint64) string {
	return fmt.Sprintf("%s:%d", vector(words...), carry)
}

func columns(add, sub, addWord, subWord string) string {
	return strings.Join([]string{add, sub, addWord, subWord}, "|")
}

// Compute the expected arithmetic using base-256 columns. big.Int only
// serializes the resulting nonnegative bytes for the comparison protocol.
func decimalBytes(littleEndian []byte) string {
	bigEndian := slices.Clone(littleEndian)
	slices.Reverse(bigEndian)
	return new(big.Int).SetBytes(bigEndian).String()
}

func byteArithmetic(x, y []byte, subtract bool) string {
	result := make([]byte, len(x))
	carry := 0
	for i, a := range x {
		b := 0
		if i < len(y) {
			b = int(y[i])
		}
		value := int(a) + b + carry
		if subtract {
			value = int(a) - b - carry
		}
		carry = 0
		switch {
		case value < 0:
			carry = 1
			value += 256
		case value >= 256:
			carry = 1
			value -= 256
		}
		result[i] = byte(value)
	}
	return fmt.Sprintf("%s:%d", decimalBytes(result), carry)
}

func byteSweep() []fixture {
	rng := rand.New(rand.NewSource(373))
	cases := make([]fixture, 1024)
	for i := range cases {
		words := i % 65
		size := words * (strconv.IntSize / 8)
		x, y := make([]byte, size), make([]byte, size)
		_, err := rng.Read(x)
		must(err)
		_, err = rng.Read(y)
		must(err)
		if i%7 == 0 {
			for j := range x {
				x[j] = 255
			}
		}
		if i%13 == 0 {
			clear(y)
		}
		scalar := rng.Uint64() & uint64(^uint(0))
		low := make([]byte, strconv.IntSize/8)
		for j := range low {
			low[j] = byte(scalar >> (8 * j))
		}
		add, sub := byteArithmetic(x, y, false), byteArithmetic(x, y, true)
		addWord, subWord := byteArithmetic(x, low, false), byteArithmetic(x, low, true)
		if size == 0 {
			addWord = fmt.Sprintf("0:%d", scalar)
			subWord = addWord
		}
		cases[i] = fixture{words, decimalBytes(x), decimalBytes(y), scalar, columns(add, sub, addWord, subWord)}
	}
	return cases
}

func main() {
	max := uint64(^uint(0))
	cases := []fixture{
		{0, "0", "0", max, columns("0:0", "0:0", pair(max, 0), pair(max, 0))},
		{2, vector(max, 0), vector(1, 0), 1, columns(pair(0, 0, 1), pair(0, max-1, 0), pair(0, 0, 1), pair(0, max-1, 0))},
		{2, vector(max, max), vector(1, 0), 1, columns(pair(1, 0, 0), pair(0, max-1, max), pair(1, 0, 0), pair(0, max-1, max))},
		{2, vector(0, 0), vector(0, 1), max, columns(pair(0, 0, 1), pair(1, 0, max), pair(0, max, 0), pair(1, 1, max))},
		{2, vector(5, 11), vector(0, 0), 0, columns(pair(0, 5, 11), pair(0, 5, 11), pair(0, 5, 11), pair(0, 5, 11))},
	}
	cases = append(cases, byteSweep()...)
	f, err := os.CreateTemp("", "review-word-vector-")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		must(enc.Encode(c))
		fmt.Fprintln(&input, strconv.IntSize, c.N, c.X, c.Y, c.Scalar)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_VECTOR_ARITH", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanVectorArith", "difftest/math/big/vector-arith/testdata/vector_test.go"))
	rows := check.LeanRows("godiff-math-big-vector-arith", len(cases), strings.NewReader(input.String()))
	for i, row := range rows {
		if row != cases[i].Want {
			log.Fatalf("row %d gave %q, want %q", i, row, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, column int
		wrong       string
	}{
		{0, 2, "0:0"}, {0, 3, "0:1"},
		{1, 0, pair(0, 0, 0)}, {2, 0, pair(0, 0, 0)},
		{3, 1, pair(0, 0, max)}, {3, 3, pair(1, 1, 0)}, {4, 2, pair(0, 5, 0)}, {4, 3, pair(0, 5, 0)},
	} {
		if strings.Split(rows[m.row], "|")[m.column] == m.wrong {
			log.Fatalf("row %d column %d accepted %q", m.row, m.column, m.wrong)
		}
	}
	log.Print("five literal vector rows and 1,024 byte-limb rows passed with Go and Lean, rejecting eight wrong expectations")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
