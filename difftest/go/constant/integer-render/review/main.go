package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/big"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	boundary := new(big.Int).Lsh(big.NewInt(1), 4095)
	below := new(big.Int).Sub(boundary, big.NewInt(1)).String()
	at := boundary.String()
	fixed := []struct {
		Word                           int64
		Big                            string
		Present, Fits32, Fits63, Small bool
	}{
		{math.MinInt64, "-18446744073709551617", true, false, false, true},
		{math.MaxInt64, "18446744073709551617", true, false, false, true},
		{-2147483649, "0", true, false, true, true},
		{-2147483648, "-1", true, true, true, true},
		{2147483647, "1", true, true, true, true},
		{2147483648, "64", false, false, true, true},
		{-4611686018427387905, below, true, false, false, true},
		{-4611686018427387904, "-" + at, true, false, true, false},
		{4611686018427387903, at, true, false, true, false},
		{4611686018427387904, "-" + below, true, false, false, true},
		{0, at, false, true, true, false},
	}
	f, err := os.CreateTemp("", "golean-constant-render-review")
	must(err)
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	var input bytes.Buffer
	wants := make([]string, 0, len(fixed))
	for _, c := range fixed {
		present := 0
		large := "<nil>"
		if c.Present {
			present = 1
			large = c.Big
		}
		fmt.Fprintln(&input, c.Word, c.Big, present)
		word := strconv.FormatInt(c.Word, 10)
		want := fmt.Sprintf("%s|%s|%s|%s|%t|%t|%t", word, word, large, large, c.Fits32, c.Fits63, c.Small)
		wants = append(wants, want)
		must(enc.Encode(struct {
			Word    int64
			Big     string
			Present bool
			Want    string
		}{c.Word, c.Big, c.Present, want}))
	}
	must(f.Close())
	rows := check.LeanRows("godiff-go-constant-integer-render", len(fixed), &input)
	for i, got := range rows {
		if got != wants[i] {
			log.Fatalf("fixture %d: Lean differs from exact control", i)
		}
	}
	must(os.Setenv("GOLEAN_CONSTANT_INTEGER_RENDER", f.Name()))
	must(check.TestInPackage("go/constant", "TestGoLeanIntegerRender", "difftest/go/constant/integer-render/testdata/render_test.go"))
	wide, ok := new(big.Int).SetString(fixed[0].Big, 10)
	if !ok {
		log.Fatal("invalid wide fixture integer")
	}
	mutations := []struct {
		name        string
		row, column int
		result      string
	}{
		{"int64 String renders unsigned", 0, 0, strconv.FormatUint(uint64(fixed[0].Word), 10)},
		{"int64 ExactString narrows to 32 bits", 1, 1, strconv.FormatInt(int64(int32(fixed[1].Word)), 10)},
		{"big integer String renders nil as zero", 5, 2, "0"},
		{"big integer ExactString truncates to int64", 0, 3, strconv.FormatInt(wide.Int64(), 10)},
		{"is32bit allows one past MaxInt32", 5, 4, "true"},
		{"is63bit excludes the minimum", 7, 5, "false"},
		{"smallInt includes 4096-bit magnitude", 8, 6, "true"},
	}
	for _, m := range mutations {
		if strings.Split(rows[m.row], "|")[m.column] == m.result {
			log.Fatalf("%s: mutant survived row %d", m.name, m.row)
		}
	}
	fmt.Printf("%d pinned Go and Lean render rows rejected %d mutations\n", len(fixed), len(mutations))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
