package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Input                    []byte
	Code, Digits, Sep, Count int
	Want                     string
}

func fraction(value string, scale float64, suffix []byte) string {
	parts := make([]string, len(suffix))
	for i, b := range suffix {
		parts[i] = strconv.Itoa(int(b))
	}
	return fmt.Sprintf("%s:%d:%s", value, math.Float64bits(scale), strings.Join(parts, ","))
}

func main() {
	cases := []fixture{
		{[]byte(".-1"), 1<<29 | 7<<16 | 3, 4097, '.', 3, "537329667|7|44|" + fraction("0", 1, []byte(".-1")) + "|negative:-1"},
		{[]byte(",+7x"), -1, 0, ',', 3, "-1|4095|44|" + fraction("0", 1, []byte(",+7x")) + "|ok:70000000"},
		{[]byte(".123456789abc"), 0, 4099, 1000, 15, "268632064|0|46|" + fraction("0", 1, []byte(".123456789abc")) + "|ok:123456789"},
		{[]byte(".1"), 0, 0, '.', 11, "0|0|46|" + fraction("0", 1, []byte(".1")) + "|panic"},
		{[]byte("92233720368547758080x"), 0, 0, '.', -1, "0|0|46|" + fraction("9223372036854775808", 1e19, []byte("x")) + "|delimiter"},
		{[]byte(strings.Repeat("0", 309) + "x"), 0, 0, '.', 1, "0|0|46|" + fraction("0", math.Inf(1), []byte("x")) + "|delimiter"},
		{[]byte("."), 0, 0, '.', 1, "0|0|46|" + fraction("0", 1, []byte(".")) + "|ok:0"},
	}
	f, err := os.CreateTemp("", "golean-fraction-review-")
	must(err)
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprint(&input, strconv.IntSize, " ", c.Code, " ", c.Digits, " ", c.Sep, " ", c.Count)
		for _, b := range c.Input {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
		must(enc.Encode(c))
	}
	must(f.Close())
	var rejected [6]int
	for i, got := range check.LeanRows("godiff-time-fraction-components", len(cases), &input) {
		c := cases[i]
		if got != c.Want {
			log.Fatalf("row %d: Lean %q want %q", i, got, c.Want)
		}
		p := strings.Split(got, "|")
		wrong := [6]string{p[0], p[1], p[2], p[3], p[4], p[3]}
		if i == 0 {
			wrong[0] = strconv.Itoa(c.Code&^(4095<<16) | 1<<16)
		}
		if i == 1 {
			wrong[1] = strconv.Itoa(c.Code >> 16)
		}
		if c.Code&(1<<28) == 0 {
			wrong[2] = "46"
		} else {
			wrong[2] = "44"
		}
		if i == 4 {
			wrong[3] = fraction("9223372036854775808", 1e20, []byte("x"))
		}
		if i == 2 {
			wrong[4] = "panic"
		}
		if i == 5 {
			wrong[5] = fraction("0", math.MaxFloat64, []byte("x"))
		}
		indices := [6]int{0, 1, 2, 3, 4, 3}
		for j, v := range wrong {
			if v != p[indices[j]] {
				rejected[j]++
			}
		}
	}
	if want := [6]int{1, 1, 1, 1, 1, 1}; rejected != want {
		log.Fatalf("mutation counts %v want %v", rejected, want)
	}
	must(os.Setenv("GOLEAN_TIME_FRACTION_COMPONENTS", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanFractionComponents", "difftest/time/fraction-components/testdata/export_test.go",
		"difftest/time/fraction-components/testdata/fraction_test.go"))
	fmt.Printf("time fraction helpers: %d pinned Go and Lean cases, mutation counts %v\n", len(cases), rejected)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
