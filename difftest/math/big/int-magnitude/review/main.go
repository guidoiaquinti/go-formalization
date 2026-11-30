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
	Words               []uint64
	Raw                 []byte
	Count               int
	Negative, NilBuffer bool
	Want                string
}

func main() {
	wordBytes := strconv.IntSize / 8
	mag := new(big.Int).Add(new(big.Int).Lsh(big.NewInt(1), uint(strconv.IntSize)), big.NewInt(5))
	encoded := "01" + strings.Repeat("00", wordBytes-1) + "05"
	cases := []fixture{
		{[]uint64{258, 0, 0}, []byte{0, 205, 0}, 1, true, false, "258|258|52480|0102|false:02"},
		{[]uint64{5, 1, 0}, []byte{128}, wordBytes + 2, false, false, "5,1|" + mag.String() + "|128|" + encoded + "|true:00" + encoded},
		{nil, nil, 0, true, true, "|0|0||true:"},
	}
	f, err := os.CreateTemp("", "golean-review-int-magnitude-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		fmt.Fprint(&input, strconv.IntSize, " ", c.Count, " ", len(c.Words))
		for _, w := range c.Words {
			fmt.Fprint(&input, " ", w)
		}
		for _, b := range c.Raw {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
		must(enc.Encode(c))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_INT_MAGNITUDE", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanIntMagnitude", "difftest/math/big/int-magnitude/testdata/magnitude_test.go"))
	var mismatches [5]int
	for i, got := range check.LeanRows("godiff-math-big-int-magnitude", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].Want {
			log.Fatalf("fixture %d: got %q, want %q", i, got, cases[i].Want)
		}
		fields := strings.Split(got, "|")
		mutants := [5]string{"", "0", "0", "", "true:" + strings.Repeat("00", cases[i].Count)}
		for j, field := range fields {
			if field != mutants[j] {
				mismatches[j]++
			}
		}
	}
	if want := [5]int{2, 2, 2, 2, 2}; mismatches != want {
		log.Fatalf("mutation mismatches %v, want %v", mismatches, want)
	}
	fmt.Printf("%d independent pinned Go and Lean fixtures, mutation mismatches %v\n", len(cases), mismatches)
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
