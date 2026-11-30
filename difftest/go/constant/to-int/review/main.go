package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Tag, Mode int
	N         string
	Extra     int
	Want      string
}

func main() {
	one := big.NewInt(1)
	near := new(big.Int).Lsh(one, 509)
	above := new(big.Int).Add(near, one)
	below := new(big.Int).Sub(near, one)
	large := new(big.Int).Lsh(one, 508)
	cases := []fixture{
		{1, 0, "1", 1, "wide:1:true"},
		{2, 0, "9223372036854775808", 1, "wide:9223372036854775808:true"},
		{2, 0, "7", 2, "unknown"},
		{3, 0, above.String(), -509, "small:1"},
		{3, 0, below.String(), -509, "small:1"},
		{3, 0, above.String(), -1, "wide:" + large.String() + ":false"},
		{3, 0, "1", 4095, "unknown"},
		{3, 2, above.String(), -509, "unknown"},
		{0, 5, "4", 1, "panic:true not numeric"},
		{3, 0, new(big.Int).Sub(large, one).String(), -508, "unknown"},
	}
	altered := []struct {
		row  int
		want string
	}{
		{0, "small:1"},
		{1, "wide:9223372036854775808:false"},
		{2, "small:3"},
		{3, "unknown"},
		{4, "unknown"},
		{5, "wide:" + new(big.Int).Add(large, big.NewInt(2)).String() + ":false"},
		{6, "wide:" + new(big.Int).Lsh(one, 4095).String() + ":false"},
		{7, "small:1"},
		{8, "unknown"},
		{9, "small:1"},
	}
	var input bytes.Buffer
	file, err := os.CreateTemp("", "golean-constant-to-int-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	encoder := gob.NewEncoder(file)
	for _, c := range cases {
		fmt.Fprintln(&input, c.Tag, c.Mode, c.N, c.Extra)
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_CONSTANT_TO_INT", file.Name()))
	must(check.TestInPackage("go/constant", "TestGoLeanToInt", "difftest/go/constant/to-int/testdata/int_test.go"))
	rows := check.LeanRows("godiff-go-constant-to-int", len(cases), &input)
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d: Lean = %q, want %q", i, got, cases[i].Want)
		}
	}
	for _, c := range altered {
		if rows[c.row] == c.want {
			log.Fatalf("row %d accepted altered result %q", c.row, c.want)
		}
	}
	fmt.Println("Ten independent ToInt fixtures pass on pinned Go and Lean and reject ten altered outcomes.")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
