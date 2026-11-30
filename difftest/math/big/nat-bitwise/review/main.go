package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	X, Y, Backing []uint64
	Tag, Length   int
	Nil           bool
	Want          string
}

func reused(length int, backing string) string {
	return fmt.Sprintf("%d:false:true:%s:%s", length, backing, backing)
}

func main() {
	const width = strconv.IntSize
	fields := func(outputs ...string) string { return strings.Join(outputs, "|") }
	cases := []fixture{
		{Nil: true, Want: fields("0:true:true::", "0:true:true::", "0:true:true::", "0:true:true::")},
		{
			X: []uint64{3, 8}, Y: []uint64{5}, Backing: []uint64{99, 98, 97, 96}, Length: 3,
			Want: fields(reused(1, "1,98,97,96"), reused(2, "2,8,97,96"), reused(2, "7,8,97,96"), reused(2, "6,8,97,96")),
		},
		{
			X: []uint64{3, 8}, Tag: 4,
			Want: fields(reused(2, "3,8,91,92"), reused(0, "0,0,91,92"), reused(2, "3,8,91,92"), reused(0, "0,0,91,92")),
		},
		{
			X: []uint64{7}, Y: []uint64{3, 1, 2, 4}, Tag: 1,
			Want: fields(reused(1, "3,91,92"), reused(1, "4,91,92"),
				"4:false:false:7,1,2,4,0,0,0,0:7,91,92", "4:false:false:4,1,2,4,0,0,0,0:7,91,92"),
		},
	}
	f, err := os.CreateTemp("", "review-nat-bitwise-")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		must(enc.Encode(c))
		nilCode := 0
		if c.Nil {
			nilCode = 1
		}
		fmt.Fprint(&input, width, " ", c.Tag, " ", len(c.X), " ", len(c.Y), " ", nilCode, " ", c.Length, " ", len(c.Backing))
		for _, words := range [][]uint64{c.X, c.Y, c.Backing} {
			for _, word := range words {
				fmt.Fprint(&input, " ", word)
			}
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_NAT_BITWISE", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanNatBitwise", "difftest/math/big/nat-bitwise/testdata/bitwise_test.go"))
	rows := check.LeanRows("godiff-math-big-nat-bitwise", len(cases), strings.NewReader(input.String()))
	for i, row := range rows {
		if row != cases[i].Want {
			log.Fatalf("row %d gave %q, want %q", i, row, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, field int
		wrong      string
	}{
		{0, 0, "0:false:true::"},
		{1, 0, reused(1, "1,0,97,96")},
		{1, 1, reused(1, "2,98,97,96")},
		{1, 2, reused(1, "7,98,97,96")},
		{2, 3, reused(2, "0,0,91,92")},
		{3, 2, "4:false:false:7,1,2,4,0,0,0,0:3,91,92"},
	} {
		if strings.Split(rows[m.row], "|")[m.field] == m.wrong {
			log.Fatalf("row %d field %d accepted %q", m.row, m.field, m.wrong)
		}
	}
	log.Print("four literal bitwise fixtures passed with Go and Lean, rejecting six wrong observations")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
