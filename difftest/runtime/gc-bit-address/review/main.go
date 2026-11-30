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
	Index, Which, Free, Scan uint16
	Bytes                    [16]uint8
	Want                     string
}

func main() {
	stripe := [16]uint8{0x80, 0, 0x89, 0x67, 0x45, 0x23, 0xab, 0xcd, 0xef, 0, 1, 2, 4, 8, 16, 32}
	cases := []fixture{
		{7, 1, 0, 0, stripe, fmt.Sprintf("1 0 128 0 128 7 %d false false", ^uint64(0xefcdab2345678900))},
		{8, 1, 8, 9, stripe, fmt.Sprintf("1 1 1 1 1 8 %d true false", ^uint64(0xefcdab2345678900))},
		{8, 1, 9, 8, stripe, fmt.Sprintf("1 1 1 1 1 8 %d false true", ^uint64(0xefcdab2345678900))},
		{127, 8, 127, 128, stripe, fmt.Sprintf("8 15 128 15 128 127 %d true false", ^uint64(0x20100804020100ef))},
		{16, 2, 16, 0, stripe, fmt.Sprintf("2 2 1 2 1 16 %d false false", ^uint64(0x00efcdab23456789))},
		{0, 0, 1, 0, [16]uint8{}, fmt.Sprintf("0 0 1 0 1 0 %d false true", ^uint64(0))},
	}
	f, err := os.CreateTemp("", "go-lean-gc-bit-address-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		fmt.Fprint(&input, c.Index, " ", c.Which, " ", c.Free, " ", c.Scan)
		for _, v := range c.Bytes {
			fmt.Fprint(&input, " ", v)
		}
		fmt.Fprintln(&input)
		must(enc.Encode(c))
	}
	must(f.Close())
	rejected := 0
	for i, got := range check.LeanRows("godiff-runtime-gc-bit-address", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].Want {
			log.Fatalf("row %d: Lean %q, literal %q", i, got, cases[i].Want)
		}
		fields := strings.Fields(got)
		for _, column := range []int{0, 1, 2, 3, 4, 5, 6, 7, 8} {
			wrong := false
			if column >= 7 {
				wrong = fields[column] == "true"
			}
			mutated := append([]string(nil), fields...)
			if column >= 7 {
				mutated[column] = fmt.Sprint(!wrong)
			} else {
				value, err := strconv.ParseUint(fields[column], 10, 64)
				must(err)
				mutated[column] = strconv.FormatUint(value^1, 10)
			}
			if got == strings.Join(mutated, " ") {
				log.Fatalf("row %d retained mutated field %d", i, column)
			}
			rejected++
		}
	}
	must(os.Setenv("GOLEAN_RUNTIME_GC_BIT_ADDRESS_REVIEW", f.Name()))
	const dir = "difftest/runtime/gc-bit-address/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanGCBitAddressReview", dir+"export_test.go", dir+"bits_review_test.go"))
	fmt.Printf("passed %d literal GC bit observations and rejected %d altered fields\n", len(cases), rejected)
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
