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

type fixture struct{ Value, Name, Want string }

func fromHex(s string) string {
	x, ok := new(big.Int).SetString(s, 16)
	if !ok {
		log.Fatal("invalid literal hex integer")
	}
	return x.String()
}

func main() {
	const digits = strconv.IntSize / 4
	zeroGroup := strings.Repeat("0", digits)
	full := strings.Repeat("f", digits)
	middle := strings.Repeat("0", digits-1) + "2"
	tail := strings.Repeat("0", digits-1) + "3"
	cases := []fixture{
		{"0", "", "0"},
		{"-15", " a ", "-f"},
		{fromHex(full), "word", full},
		{fromHex("-1" + zeroGroup), "a=b|c", "-1" + zeroGroup + "_"},
		{fromHex("1" + middle + tail), "[]", "1" + middle + "_" + tail + "_"},
	}
	f, err := os.CreateTemp("", "review-nat-debug-")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		must(enc.Encode(c))
		fmt.Fprint(&input, strconv.IntSize, " ", c.Value)
		for i := range len(c.Name) {
			fmt.Fprint(&input, " ", c.Name[i])
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_NAT_DEBUG", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanNatDebug", "difftest/math/big/nat-debug/testdata/debug_test.go"))
	rows := check.LeanRows("godiff-math-big-nat-debug", len(cases), strings.NewReader(input.String()))
	for i, row := range rows {
		c := cases[i]
		want := c.Want + "|" + c.Name + "=" + c.Want
		if row != want {
			log.Fatalf("row %d gave %q, want %q", i, row, want)
		}
	}
	for _, m := range []struct {
		row   int
		wrong string
	}{
		{0, "0|0"}, {1, "-f|a=-f"}, {2, full + "_|word=" + full + "_"},
		{3, "-1_" + zeroGroup + "|a=b|c=-1_" + zeroGroup},
		{4, "1" + middle + tail + "|[]=1" + middle + tail},
	} {
		if rows[m.row] == m.wrong {
			log.Fatalf("row %d accepted %q", m.row, m.wrong)
		}
	}
	log.Print("five literal debug-format rows passed on Go and Lean, rejecting five wrong observations")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
