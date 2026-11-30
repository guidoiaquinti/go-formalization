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
	Limit string
	Draws []uint32
	Want  string
}

func main() {
	const max32 = 1<<32 - 1
	narrowWidth := strconv.IntSize / 32
	wideWidth := (65 + strconv.IntSize - 1) / strconv.IntSize * narrowWidth
	pack := func(width int, attempts ...[]uint32) []uint32 {
		script := make([]uint32, width*len(attempts))
		for i, draws := range attempts {
			copy(script[i*width:(i+1)*width], draws)
		}
		return script
	}
	cases := []struct {
		fixture
		bits, width int
		altered     []string
	}{
		{fixture{"5", pack(narrowWidth, []uint32{5}, []uint32{max32 - 3, max32}, []uint32{1}), fmt.Sprintf("4:%d|4:%d", 2*narrowWidth, 2*narrowWidth)}, 3, narrowWidth, []string{
			fmt.Sprintf("5:%d|5:%d", narrowWidth, narrowWidth),
			fmt.Sprintf("1:%d|1:%d", 3*narrowWidth, 3*narrowWidth),
		}},
		{fixture{"18446744073709551615", pack(2, []uint32{7, 1}, nil), "4294967303:2|4294967303:2"}, 64, 2, []string{"7:2|7:2", "30064771073:2|30064771073:2"}},
		{fixture{"18446744073709551617", pack(wideWidth, []uint32{7, 0, max32, max32}, []uint32{6, 0, max32 - 1, max32}, nil), fmt.Sprintf("6:%d|6:%d", 2*wideWidth, 2*wideWidth)}, 65, wideWidth, []string{
			fmt.Sprintf("7:%d|7:%d", wideWidth, wideWidth),
			fmt.Sprintf("0:%d|0:%d", 3*wideWidth, 3*wideWidth),
		}},
		{fixture{"-5", pack(narrowWidth, []uint32{3}), "-|0:0"}, 3, narrowWidth, []string{fmt.Sprintf("-|3:%d", narrowWidth)}},
		{fixture{"0", nil, "-|0:0"}, 0, 0, []string{"-|exhausted:0"}},
	}
	file, err := os.CreateTemp("", "go-lean-nat-random-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input strings.Builder
	for _, c := range cases {
		n := 0
		if c.width != 0 {
			n = len(c.Draws) / c.width
		}
		fmt.Fprint(&input, c.Limit, " ", c.bits, " ", c.width, " ", n)
		for _, d := range c.Draws {
			fmt.Fprint(&input, " ", d)
		}
		fmt.Fprintln(&input)
		must(enc.Encode(c.fixture))
	}
	must(file.Close())
	rejected := 0
	for i, got := range check.LeanRows("godiff-math-big-nat-random", len(cases), strings.NewReader(input.String())) {
		c := cases[i]
		if got != c.Want {
			log.Fatalf("fixture %d: got %q, want %q", i, got, c.Want)
		}
		for _, mutant := range c.altered {
			if mutant == got {
				log.Fatalf("fixture %d: altered observation survived", i)
			}
			rejected++
		}
	}
	must(os.Setenv("GOLEAN_NAT_RANDOM", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanNatRandom", "difftest/math/big/nat-random/testdata/random_test.go"))
	fmt.Printf("passed %d literal cases and rejected %d altered observations\n", len(cases), rejected)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
