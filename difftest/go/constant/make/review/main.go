package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Tag  int
	N, D string
	Raw  []byte
	Want string
}

func main() {
	power := func(n uint) *big.Int { return new(big.Int).Lsh(big.NewInt(1), n) }
	p4094, p4095 := power(4094), power(4095)
	half := power(4095 - 512)
	tieEven := new(big.Int).Add(p4095, half)
	tieOdd := new(big.Int).Add(p4095, new(big.Int).Mul(big.NewInt(3), half))
	tieRoundUp := new(big.Int).Add(p4095, new(big.Int).Mul(big.NewInt(4), half))
	rational := func(n, d, render string) fixture { return fixture{Tag: 4, N: n, D: d, Want: render + "|" + render} }
	cases := []fixture{
		rational(p4094.String(), "1", "rat:"+p4094.String()+"/1"),
		rational(p4095.String(), "1", "float:"+p4095.String()+"/1:false"),
		rational("1", p4094.String(), "rat:1/"+p4094.String()),
		rational("1", p4095.String(), "float:1/"+p4095.String()+":false"),
		rational(tieEven.String(), "1", "float:"+p4095.String()+"/1:false"),
		rational("-"+tieOdd.String(), "1", "float:-"+tieRoundUp.String()+"/1:false"),
		{Tag: 3, N: "9223372036854775808", D: "1", Want: "large:9223372036854775808:true|-"},
		{Tag: 5, N: "-3", D: "8", Want: "float:-3/8:true|-"},
		{Tag: 11, N: "0", D: "1", Want: "float:0/1:false|-"},
		{Tag: 7, N: "0", D: "1", Want: "panic|-"},
	}
	f, err := os.CreateTemp("", "golean-review-constant-make-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		fmt.Fprintln(&input, c.Tag, c.N, c.D)
		must(enc.Encode(c))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_CONSTANT_MAKE", f.Name()))
	must(check.TestInPackage("go/constant", "TestGoLeanConstantMake", "difftest/go/constant/make/testdata/make_test.go"))
	var cutoff, ties, identity int
	for i, got := range check.LeanRows("godiff-go-constant-make", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].Want {
			log.Fatalf("fixture %d differs from the independently specified result", i)
		}
		result := strings.Split(got, "|")[0]
		switch i {
		case 1, 3:
			if result != "rat:"+cases[i].N+"/"+cases[i].D {
				cutoff++
			}
		case 4:
			up := new(big.Int).Add(p4095, new(big.Int).Mul(big.NewInt(2), half))
			if result != "float:"+up.String()+"/1:false" {
				ties++
			}
		case 5:
			down := new(big.Int).Add(p4095, new(big.Int).Mul(big.NewInt(2), half))
			if result != "float:-"+down.String()+"/1:false" {
				ties++
			}
		case 6, 7:
			if result != strings.TrimSuffix(result, ":true")+":false" {
				identity++
			}
		case 8:
			if result != "float:0/1:true" {
				identity++
			}
		}
	}
	if cutoff != 2 || ties != 2 || identity != 3 {
		log.Fatalf("mutation mismatches %d,%d,%d", cutoff, ties, identity)
	}
	fmt.Printf("%d independent pinned Go and Lean fixtures, mutation mismatches %d,%d,%d\n", len(cases), cutoff, ties, identity)
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
