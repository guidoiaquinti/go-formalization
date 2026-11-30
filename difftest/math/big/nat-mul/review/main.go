package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Z, X, Y, Want              string
	M, N, Cap, Len, Nil, Alias int
	Scalar, Carry              uint64
}

func main() {
	const width = strconv.IntSize
	base := new(big.Int).Lsh(big.NewInt(1), width)
	window := func(limbs ...int64) string {
		n := new(big.Int)
		for i := len(limbs) - 1; i >= 0; i-- {
			n.Mul(n, base)
			n.Add(n, big.NewInt(limbs[i]))
		}
		return n.String()
	}
	wire := func(length, cap, nilBit, reused int, result, old string) string {
		return fmt.Sprintf("%d:%d:%d:%d:%s:%s", length, cap, nilBit, reused, result, old)
	}
	keep := func(length, cap int, value string) string { return wire(length, cap, 0, 1, value, value) }
	detach := func(length, cap int, value, old string) string { return wire(length, cap, 0, 0, value, old) }
	lit := func(fields ...string) string { return strings.Join(fields, "|") }
	x, y := window(1, 1), window(0, 1)
	aliasX, aliasY := window(1, 1, 7, 9), window(5, 1, 9, 11)
	cases := []fixture{
		{"0", "0", "3", lit(wire(0, 0, 1, 1, "0", "0"), wire(0, 0, 1, 1, "0", "0"), detach(1, 1, "4", "0"), "0", "0"), 0, 1, 0, 0, 1, 0, 6, 4},
		{aliasX, x, y, lit(detach(3, 8, window(0, 1, 1), aliasX), detach(3, 8, window(1, 2, 1), aliasX),
			keep(2, 4, window(5, 2, 0, 9)), window(0, 1, 1), window(1, 2, 1)), 2, 2, 4, 2, 0, 1, 2, 3},
		{aliasY, x, window(5, 1), lit(detach(3, 8, window(5, 6, 1), aliasY), keep(3, 4, window(1, 2, 1)),
			keep(1, 4, window(7, 1, 9, 11)), window(5, 6, 1), window(1, 2, 1)), 2, 2, 4, 2, 0, 2, 0, 7},
		{window(-1, 10), window(-1, 1), "2", lit(keep(2, 2, window(-2, 2)), keep(2, 2, window(1, -2, 1)),
			keep(2, 2, window(-1, 2)), window(-2, 2), window(1, -2, 1)), 1, 1, 2, 1, 0, 1, 2, 1},
	}
	var incorrectlyReusedSquare string
	for _, n := range []int{12, 40, 80} {
		limbs := make([]int64, n)
		limbs[0], limbs[n-1] = 1, 1
		square := make([]int64, 2*n-1)
		square[0], square[n-1], square[2*n-2] = 1, 2, 1
		value, result := window(limbs...), window(square...)
		z, alias := "11", 0
		if n == 80 {
			z, alias = value, 1
		}
		resultWire := keep(2*n-1, 2*n, result)
		if alias != 0 {
			incorrectlyReusedSquare = resultWire
			resultWire = detach(2*n-1, 2*n+4, result, z)
		}
		cases = append(cases, fixture{z, value, value, lit(resultWire, resultWire, keep(n, 2*n, value), result, result), n, n, 2 * n, n, 0, alias, 1, 0})
	}
	f, err := os.CreateTemp("", "nat-mul-review-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		must(enc.Encode(c))
		fmt.Fprintln(&input, width, c.Z, c.Cap, c.Len, c.Nil, c.X, c.M, c.Y, c.N, c.Scalar, c.Carry, c.Alias)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_NAT_MUL", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanNatMul", "difftest/math/big/nat-mul/testdata/mul_test.go"))
	rows := check.LeanRows("godiff-math-big-nat-mul", len(cases), strings.NewReader(input.String()))
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d different product observations", i)
		}
	}
	for _, m := range []struct {
		row, col int
		wrong    string
	}{
		{0, 2, wire(0, 0, 1, 1, "0", "0")},
		{1, 0, keep(3, 4, window(0, 1, 1))},
		{1, 2, keep(2, 4, window(2, 2, 0, 9))},
		{2, 1, detach(3, 8, window(1, 2, 1), aliasY)},
		{2, 2, keep(1, 4, "7")}, {3, 3, window(-2, 1)},
		{4, 4, "1"}, {5, 3, "1"}, {6, 1, incorrectlyReusedSquare},
	} {
		if strings.Split(rows[m.row], "|")[m.col] == m.wrong {
			log.Fatalf("row %d operation %d accepted incorrect result", m.row, m.col)
		}
	}
	fmt.Println("Seven pinned Go and Lean multiplication fixtures reject nine incorrect observations")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
