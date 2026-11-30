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
	X, Y       string
	Mode, Z, R int
	Want       string
}

func main() {
	cases := []fixture{
		{"5", "2", 0, 1, 1, "2:1"},
		{"7", "2", 0, 1, 1, "4:-1"},
		{"-5", "2", 4, 1, 1, "-3:1"},
		{"-5", "2", 5, 1, 1, "-2:-1"},
		{"9", "2", 0, 4, 4, "-1:-1"},
		{"9", "2", 0, 3, 3, "-1:-1"},
		{"1", "2", 0, 0, 3, "nil:0"},
		{"1", "2", 0, 1, 1, "0:1"},
		{"1", "2", 5, 1, 0, "1:nil"},
		{"18446744073709551617", "2", 0, 2, 2, "0:0"},
		{"18446744073709551617", "2", 0, 4, 4, "1:1"},
		{"0", "0", 2, 1, 0, "panic:division by zero"},
		{"9", "2", 1, 1, 1, "panic:unsupported rounding mode"},
		{"3", "18446744073709551625", 5, 2, 2, "-18446744073709551624:-18446744073709551624"},
		{"3", "18446744073709551625", 5, 1, 3, "1:-18446744073709551616"},
		{"18446744073709551626", "18446744073709551619", 5, 1, 3, "2:0"},
		{"18446744073709551626", "18446744073709551619", 5, 1, 1, "2:-18446744073709551612"},
		{"84162174424773976129543159978948644304728951662271655726652179970845394260490870707516490082067447379149465935650965682744237844723724083742111150494556407594041562697221756135822604149229958326589314604512313345", "18446744073709551619", 5, 1, 3, "4562440617622195218641171605700291324893228507248559930579192517899275167208677386505912811317371399778642309573594407310688704721375437998252661319722214188251994674360264950082874192246603777:-18446744073709551618"},
	}
	file, err := os.CreateTemp("", "int-divide-review-*")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input strings.Builder
	for _, c := range cases {
		must(enc.Encode(c))
		same := 0
		if c.Z >= 2 && c.Z == c.R {
			same = 1
		}
		capacity := func(slot int) int {
			switch slot {
			case 0:
				return 0
			case 1, 4:
				return 1
			default:
				text := c.X
				if slot == 3 {
					text = c.Y
				}
				d, ok := new(big.Int).SetString(text, 10)
				if !ok {
					log.Fatalf("bad fixture %q", text)
				}
				return cap(d.Bits())
			}
		}
		fmt.Fprintln(&input, c.X, c.Y, c.Mode, c.Z, c.R, same, strconv.IntSize, capacity(c.Z), capacity(c.R))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_INT_DIVIDE", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanIntDivide", "difftest/math/big/int-divide/testdata/divide_test.go"))
	rows := check.LeanRows("godiff-math-big-int-divide", len(cases), strings.NewReader(input.String()))
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d: got %q want %q", i, got, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row   int
		wrong string
	}{
		{0, "3:-1"}, {1, "3:1"}, {2, "-2:-1"}, {3, "-3:1"},
		{4, "1:1"}, {5, "4:1"}, {6, "nil:1"}, {8, "1:-1"},
		{9, "1:1"}, {10, "0:0"}, {11, "0:nil"}, {12, "4:1"},
		{13, "-18446744073709551622:-18446744073709551622"},
		{14, "1:0"},
		{15, "2:-18446744073709551612"},
		{16, "2:0"},
		{17, strings.SplitN(cases[17].Want, ":", 2)[0] + ":0"},
	} {
		if rows[m.row] == m.wrong {
			log.Fatalf("row %d accepted mutant %q", m.row, m.wrong)
		}
	}
	fmt.Println("Eighteen pinned Go and Lean fixtures reject seventeen incorrect division observations")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
