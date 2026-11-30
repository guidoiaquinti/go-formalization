package main

import (
	"bytes"
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/encoding/json/v2/intern/review/testdata/intern_test.go"
	if err := check.TestInPackage("encoding/json/v2", "TestGoLeanInternIndependent", fixture); err != nil {
		log.Fatal(err)
	}
	rows := []struct {
		lo, hi                          uint32
		cache                           int
		current, old, want, alternative string
	}{
		{0, 0, 1, "ab", "", "4288251952|-|225|false", "0|-|225|false"},
		{1, 0, 1, "ABC", "ABC", "3195255996|81|81|true", "945732795|81|81|true"},
		{0, 1, 1, "ABCD", "abc", "945732795|127|162|false", "945732795|127|81|false"},
		{4294967295, 2147483648, 1, "ABCDEFG", "", "881090863|-|127|false", "881090863|-|81|false"},
		{19088743, 2309737967, 1, "ABCDEFGH", "", "3528197697|-|0|false", "3528197697|-|127|false"},
		{2309737967, 19088743, 1, "ABCDEFGH-Y-12345678", "ABCDEFGH-X-12345678", "3997020113|238|238|false", "3997020113|238|238|true"},
		{0, 0, 1, strings.Repeat("a", 256), strings.Repeat("a", 256), "4288251952|0|0|true", "4288251952|-|-|false"},
		{0, 0, 1, strings.Repeat("a", 257), strings.Repeat("a", 256), "4288251952|0|-|false", "4288251952|0|0|false"},
		{1, 1, 0, "ab", "ab", "551219527|-|-|false", "551219527|225|225|true"},
		{0, 0, 1, "\xff", "ab", "4288251952|225|-|false", "4288251952|225|225|false"},
	}
	var wire bytes.Buffer
	for _, r := range rows {
		fmt.Fprint(&wire, r.lo, " ", r.hi, " ", r.cache)
		for _, value := range []string{r.current, r.old} {
			fmt.Fprint(&wire, " -2")
			for _, b := range []byte(value) {
				fmt.Fprint(&wire, " ", b)
			}
		}
		fmt.Fprintln(&wire)
	}
	for i, got := range check.LeanRows("godiff-jsonv2-intern", len(rows), &wire) {
		r := rows[i]
		if got != r.want || got == r.alternative {
			log.Fatalf("row %d: got %q, want %q, alternative %q", i, got, r.want, r.alternative)
		}
	}
	log.Printf("checked %d independent Lean rows and rejected %d alternative receipts", len(rows), len(rows))
}
