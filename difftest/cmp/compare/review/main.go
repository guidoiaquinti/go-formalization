package main

import (
	"cmp"
	"fmt"
	"log"
	"math"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	input          string
	goResult, want int
	mutantName     string
	mutantResult   int
}

func floatFixture(x, y uint64, want int, mutantName string, mutantResult int) fixture {
	return fixture{fmt.Sprintf("f64 %d %d", x, y), cmp.Compare(math.Float64frombits(x), math.Float64frombits(y)), want, mutantName, mutantResult}
}

func main() {
	const positiveNaN = 0x7ff0000000000013
	const negativeNaN = 0xfff8000000000314
	const negInf = 0xfff0000000000000
	const negZero = 0x8000000000000000
	const posInf = 0x7ff0000000000000
	const highUint = uint64(1) << 63
	type text string
	rows := []fixture{
		floatFixture(positiveNaN, negInf, -1, "NaN treated as unordered", 0),
		floatFixture(posInf, negativeNaN, 1, "NaN treated as unordered", 0),
		floatFixture(negativeNaN, positiveNaN, 0, "compare NaN representations", 1),
		floatFixture(negZero, 0, 0, "distinguish signed zero", -1),
		floatFixture(0, negZero, 0, "distinguish signed zero", 1),
		floatFixture(1, 0, 1, "flush subnormal to zero", 0),
		{"f32 4290772994 2139095040", cmp.Compare(math.Float32frombits(4290772994), float32(math.Inf(1))), -1, "NaN treated as unordered", 0},
		{"s 128 127", cmp.Compare(text("\x80"), text("\x7f")), 1, "compare signed string bytes", -1},
		{"s 255 255,0", cmp.Compare(text("\xff"), text("\xff\x00")), -1, "ignore prefix length", 0},
		{"i 9223372036854775808 0", cmp.Compare(highUint, uint64(0)), 1, "compare uint64 as signed", -1},
	}
	var input strings.Builder
	for _, row := range rows {
		fmt.Fprintln(&input, row.input)
	}
	output := check.LeanRows("godiff-cmp-compare", len(rows), strings.NewReader(input.String()))
	for i, row := range rows {
		if row.goResult != row.want || output[i] != strconv.Itoa(row.want) || row.mutantResult == row.want {
			log.Fatalf("%s: Go %d, Lean %s, expected %d; mutant %s yielded %d", row.input, row.goResult, output[i], row.want, row.mutantName, row.mutantResult)
		}
	}
	fmt.Printf("cmp.Compare: %d independent cases agreed and each rejected its incorrect expectation\n", len(rows))
}
