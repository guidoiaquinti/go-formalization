package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/big"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Kind, Precision, Mode, Accuracy int
	Negative                        bool
	Value                           string
	Word, Binary, Requested         uint64
	Raw                             []byte
	Want                            string
}

func main() {
	clamp := uint64(math.MaxUint32)
	if strconv.IntSize == 64 {
		clamp++
	}
	den := new(big.Int).Lsh(big.NewInt(1), 1074).String()
	cases := []fixture{
		{2, 0, 0, -1, true, "-18446744073709551617", 0, 0xfff8000000000011, clamp, []byte{0, 255},
			"0:true:64:0:0|0:false:64:0:0|0:false:64:0:0|18446744073709551617/1:true:65:0:0|inf:true:4294967295:0:0|panic:Float.SetFloat64(NaN):inf:true:53:0:-1|panic:NewFloat(NaN)|0,255"},
		{1, 8, 0, 1, true, "-3", 1 << 63, 1<<63 | 1, 0, []byte{65},
			"9223372036854775808/1:true:8:0:0|9223372036854775808/1:false:8:0:0|9223372036854775808/1:true:8:0:0|3/1:true:8:0:0|0:true:0:0:1|1/" + den + ":true:8:0:0|1/" + den + ":true:53:0:0|65"},
		{0, 0, 0, 1, false, "0", 129, 1 << 63, 4, nil,
			"129/1:false:64:0:0|129/1:false:64:0:0|129/1:false:64:0:0|0:false:64:0:0|0:false:4:0:0|0:true:53:0:0|0:true:53:0:0|"},
	}
	f, err := os.CreateTemp("", "golean-review-float-construct-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		sign := 0
		if c.Negative {
			sign = 1
		}
		fmt.Fprint(&input, c.Kind, " ", sign, " ", c.Precision, " ", c.Mode, " ", c.Accuracy, " ", c.Value, " ", c.Word, " ", c.Binary, " ", c.Requested)
		for _, b := range c.Raw {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
		must(enc.Encode(c))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_BIG_FLOAT_CONSTRUCT", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanFloatConstruct", "difftest/math/big/float-construct/testdata/construct_test.go"))
	var mismatches [8]int
	for i, got := range check.LeanRows("godiff-math-big-float-construct", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].Want {
			log.Fatalf("fixture %d differs from its independently specified result", i)
		}
		fields := strings.Split(got, "|")
		mutants := [8]string{"0:false:64:0:0", "0:true:64:0:0", fields[1], "0:false:64:0:0", "0:false:0:0:0",
			"0:false:53:0:0", "0:false:53:0:0", ""}
		for j, field := range fields {
			if field != mutants[j] {
				mismatches[j]++
			}
		}
	}
	if want := [8]int{3, 3, 1, 2, 3, 3, 3, 2}; mismatches != want {
		log.Fatalf("mutation mismatches %v, want %v", mismatches, want)
	}
	fmt.Printf("%d independent pinned Go and Lean fixtures, mutation mismatches %v\n", len(cases), mismatches)
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
