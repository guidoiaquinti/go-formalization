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
	U, V, Z, Want         string
	UWords, QWords, Depth int
}
type literal struct {
	fixture
	altered string
}

func main() {
	word := func(n int) *big.Int { return new(big.Int).Lsh(big.NewInt(1), uint(n*strconv.IntSize)) }
	divisor := func(n int) *big.Int {
		half := new(big.Int).Rsh(word(n), 1)
		return half.Add(half, big.NewInt(101))
	}
	v39, v40 := divisor(39), divisor(40)
	makeU := func(v *big.Int) *big.Int {
		out := new(big.Int).Mul(v, big.NewInt(7))
		return out.Add(out, big.NewInt(19))
	}
	u39, u40 := makeU(v39), makeU(v40)
	less39, less40 := new(big.Int).Sub(v39, big.NewInt(1)), new(big.Int).Sub(v40, big.NewInt(1))
	high := new(big.Int).Mul(word(2), big.NewInt(3))
	dirty := new(big.Int).Add(high, new(big.Int).Mul(word(1), big.NewInt(2)))
	dirty.Add(dirty, big.NewInt(95))
	add := func(v *big.Int, n int64) *big.Int { return new(big.Int).Add(v, big.NewInt(n)) }
	remake := func(u, v, z *big.Int, uWords, qWords, depth int, q, r *big.Int, alt string) literal {
		return literal{fixture{u.String(), v.String(), z.String(), q.String() + "|" + r.String(), uWords, qWords, depth}, alt}
	}
	z := big.NewInt(0)
	maxWord := add(word(1), -1)
	cases := []literal{
		remake(z, v39, dirty, 42, 3, 0, z, z, dirty.String()+"|0"),
		remake(z, v40, dirty, 0, 3, 1, z, z, dirty.String()+"|0"),
		remake(big.NewInt(17), v39, dirty, 41, 3, 2, dirty, big.NewInt(17), "0|17"),
		remake(big.NewInt(17), v40, dirty, 41, 3, 3, dirty, big.NewInt(17), "0|17"),
		remake(u39, v39, dirty, 42, 3, 0, add(high, 7), big.NewInt(19), add(dirty, 7).String()+"|19"),
		remake(u40, v40, dirty, 43, 3, 1, add(dirty, 7), big.NewInt(19), add(high, 7).String()+"|19"),
		remake(less39, v39, dirty, 42, 3, 3, new(big.Int).Sub(dirty, big.NewInt(95)), less39, dirty.String()+"|"+less39.String()),
		remake(less40, v40, dirty, 43, 3, 0, dirty, less40, "0|"+less40.String()),
		remake(u39, v39, maxWord, 42, 1, 0, big.NewInt(7), big.NewInt(19), "6|19"),
		remake(u40, v40, maxWord, 43, 1, 2, big.NewInt(6), big.NewInt(19), "7|19"),
	}
	f, err := os.CreateTemp("", "go-lean-div-step-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		fmt.Fprintln(&input, strconv.IntSize, 40, c.QWords, c.U, c.V, c.Z)
		must(enc.Encode(c.fixture))
	}
	must(f.Close())
	for i, got := range check.LeanRows("godiff-math-big-div-recursive-step", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].Want || got == cases[i].altered {
			log.Fatalf("row %d: Lean %q, literal %q, altered %q", i, got, cases[i].Want, cases[i].altered)
		}
	}
	must(os.Setenv("GOLEAN_BIG_DIV_RECURSIVE_STEP", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanDivRecursiveStep", "difftest/math/big/div-recursive-step/testdata/div_step_test.go"))
	fmt.Printf("passed %d literal division updates and rejected %d altered results\n", len(cases), len(cases))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
