package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type operand struct {
	Tag  int
	N, D string
	Exp  int
}

type fixture struct {
	Op   int
	X, Y operand
	Want string
}

func main() {
	file, err := os.CreateTemp("", "golean-constant-binary-op-*.gob")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	encoder := gob.NewEncoder(writer)
	compare := func(label string, cases []fixture) {
		var input bytes.Buffer
		for _, c := range cases {
			fmt.Fprintln(&input, c.Op, c.X.Tag, c.X.N, c.X.D, c.X.Exp, c.Y.Tag, c.Y.N, c.Y.D, c.Y.Exp)
		}
		for i, row := range check.LeanRows("godiff-go-constant-binary-op", len(cases), &input) {
			cases[i].Want = row
			must(encoder.Encode(cases[i]))
		}
		fmt.Printf("%s: %d BinaryOp rows from Lean\n", label, len(cases))
	}

	var edges []fixture
	base := []operand{
		{0, "0", "1", 0}, {1, "0", "1", 0}, {2, "0", "1", 0}, {2, "1", "1", 0},
		{3, "16711808", "4", 0}, {4, "0", "1", 0}, {4, "-1", "1", 0},
		{4, "-9223372036854775808", "1", 0}, {4, "9223372036854775807", "1", 0},
		{5, "9223372036854775808", "1", 0}, {5, "0", "1", 0},
		{6, "7", "3", 0}, {6, "0", "1", 0}, {7, "123", "1", -9},
		{7, "-123", "1", -9}, {8, "-1", "0", 0}, {8, "-1", "1", 0}, {8, "1", "1", 0},
		{9, "10", "-3", 0}, {9, "0", "0", 0}, {10, "-3", "5", 0}, {11, "4", "8", -6},
	}
	large := new(big.Int).Lsh(big.NewInt(1), 4094).String()
	base = append(base, operand{6, large, "1", 0}, operand{6, "1", large, 0})
	for op := range 13 {
		for _, x := range base {
			for _, y := range base {
				edges = append(edges, fixture{Op: op, X: x, Y: y})
			}
		}
	}
	compare("boundaries", edges)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			cases := make([]fixture, 5_000)
			for i := range cases {
				x, y := sample(rng), sample(rng)
				op := rng.Intn(13)
				if i%2 == 0 {
					op = rng.Intn(4)
				}
				cases[i] = fixture{Op: op, X: x, Y: y}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), cases)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_CONSTANT_BINARY_OP", file.Name()))
	must(check.TestInPackage("go/constant", "TestGoLeanBinaryOp", "difftest/go/constant/binary-op/testdata/binary_op_test.go"))
}

func sample(rng *rand.Rand) operand {
	tag := rng.Intn(12)
	n := big.NewInt(int64(rng.Uint64()))
	d := big.NewInt(int64(rng.Uint64()))
	switch tag {
	case 2:
		n.SetInt64(rng.Int63n(2))
	case 3:
		n.Abs(n)
		d.SetInt64(rng.Int63n(12))
	case 5, 6, 7:
		n.Lsh(n, uint(rng.Intn(600)))
		n.Add(n, new(big.Int).SetUint64(rng.Uint64()))
	}
	if tag == 6 {
		d.Abs(d).Add(d, big.NewInt(1))
		d.Lsh(d, uint(rng.Intn(600)))
	}
	if tag == 8 {
		d.SetInt64(rng.Int63n(2))
	}
	return operand{tag, n.String(), d.String(), rng.Intn(121) - 60}
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
