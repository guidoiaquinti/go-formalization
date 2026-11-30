package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/big"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	N, D string
	Bits uint64
	Want string
}

func main() {
	power := func(bits uint) *big.Int { return new(big.Int).SetBit(new(big.Int), int(bits), 1) }
	dyadic := func(exp uint) string { return power(exp).String() }
	r := new(big.Rat).SetFrac(big.NewInt(1), power(151))
	if x, exact := r.Float32(); math.Float32bits(x) != 0 || !exact {
		log.Fatalf("pinned Float32 failed underflow control: %v %t", x, exact)
	}
	r.SetFrac(big.NewInt(1), power(1076))
	if x, exact := r.Float64(); math.Float64bits(x) != 0 || !exact {
		log.Fatalf("pinned Float64 failed underflow control: %v %t", x, exact)
	}
	makeRow := func(n, d string, input uint64, f32 uint32, e32 bool, f64 uint64, e64 bool, setter string) fixture {
		private32, private64 := f32&^(1<<31), f64&^(1<<63)
		return fixture{n, d, input, fmt.Sprintf("%d:%t|%d:%t|%d:%t|%d:%t|%s", f32, e32, f64, e64, private32, e32, private64, e64, setter)}
	}
	cases := []fixture{
		makeRow("1", dyadic(151), 0x7ff0000000000000, 0, true, 872<<52, true, "false:1/"+dyadic(151)),
		makeRow("-1", dyadic(150), 0x8000000000000000, 1<<31, false, 1<<63|873<<52, true, "true:0/1"),
		makeRow("1", dyadic(149), 0x3ff8000000000000, 1, true, 874<<52, true, "true:3/2"),
		makeRow("1", dyadic(1076), 0x7ff8000000000042, 0, true, 0, true, "false:1/"+dyadic(1076)),
		makeRow("-1", dyadic(1075), 1, 1<<31, true, 1<<63, false, "true:1/"+dyadic(1074)),
		makeRow("1", dyadic(1074), 1<<63|1, 0, true, 1, true, "true:-1/"+dyadic(1074)),
		makeRow("16777217", "16777216", 0xfff0000000000000, 0x3f800000, false, 0x3ff0000010000000, true, "false:16777217/16777216"),
		makeRow("1", "3", 0x3fd0000000000000, 0x3eaaaaab, false, 0x3fd5555555555555, false, "true:1/4"),
	}
	file, err := os.CreateTemp("", "rat-ieee-review-*")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprintln(&input, c.N, c.D, c.Bits)
		must(enc.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_RAT_IEEE", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanRatIEEE", "difftest/math/big/rat-ieee/testdata/rat_test.go"))
	rows := check.LeanRows("godiff-math-big-rat-ieee", len(cases), &input)
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d: got %q want %q", i, got, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, col int
		wrong    string
	}{
		{0, 0, "0:false"}, {1, 0, "0:false"}, {2, 2, "0:false"}, {3, 1, "0:false"}, {3, 4, "true:0/1"},
		{4, 1, "0:false"}, {4, 3, "0:true"}, {5, 3, "0:false"}, {5, 4, "true:1/" + dyadic(1074)},
		{6, 0, "1065353217:false"}, {7, 4, "true:1/3"},
	} {
		if strings.Split(rows[m.row], "|")[m.col] == m.wrong {
			log.Fatalf("row %d column %d accepted mutant", m.row, m.col)
		}
	}
	fmt.Println("Eight pinned Go and Lean fixtures reject eleven incorrect IEEE observations. Both direct underflow flags agree with the pinned finding.")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
