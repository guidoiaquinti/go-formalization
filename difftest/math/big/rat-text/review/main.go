package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	N, D              string
	Precision, Length int
	Backing           []byte
	Want              string
}

func main() {
	rows := []fixture{
		{"0", "0", 0, 0, nil, observation("0:true", "1:false", "0/1", "", "false", "0", "0", "", "false", "0", "0", "0:true")},
		{"-7", "1", -2, 1, []byte("!cc"), observation("-7:true", "1:true", "!-7/1", "!-7", "false", "-7", "!-7", "!-7", "true", "-7", "-7", "0:true")},
		{"3", "17", 0, 1, []byte("!cc"), observation("3:true", "17:true", "!3/17", "!3/", "false", "3/17", "!3/17", "!3/", "false", "3/17", "0", "0:false")},
		{"-1", "8", 2, 0, nil, observation("-1:true", "8:true", "-1/8", "", "false", "-1/8", "-1/8", "", "false", "-1/8", "-0.13", "3:true")},
		{"-1", "999", 2, 0, nil, observation("-1:true", "999:true", "-1/999", "", "false", "-1/999", "-1/999", "", "false", "-1/999", "-0.00", "0:false")},
		{"1", "6", 2, 0, nil, observation("1:true", "6:true", "1/6", "", "false", "1/6", "1/6", "", "false", "1/6", "0.17", "1:false")},
	}
	f, err := os.CreateTemp("", "golean-rat-text-review-")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, row := range rows {
		must(enc.Encode(row))
		fmt.Fprint(&input, row.N, " ", row.D, " ", row.Precision, " ", row.Length)
		for _, b := range row.Backing {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	wrong := [9]string{"0:false", "1:true", "", "0", "0/1", "", "", "0", "0:true"}
	var rejected [9]int
	for i, got := range check.LeanRows("godiff-big-rat-text", len(rows), &input) {
		if got != rows[i].Want {
			log.Fatalf("row %d: got %q, expected %q", i, got, rows[i].Want)
		}
		for j, field := range strings.Split(got, "|") {
			if field != wrong[j] {
				rejected[j]++
			}
		}
	}
	if want := [9]int{6, 5, 6, 6, 6, 6, 6, 4, 4}; rejected != want {
		log.Fatalf("mutant rejection counts %v, expected %v", rejected, want)
	}
	must(os.Setenv("GOLEAN_BIG_RAT_TEXT_ROWS", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanRatText", "difftest/math/big/rat-text/testdata/bridge_test.go", "difftest/math/big/rat-text/testdata/text_test.go"))
	must(check.TestInPackage("math/big", "TestGoLeanRatTextAliases", "difftest/math/big/rat-text/review/testdata/aliases_test.go"))
	fmt.Printf("rational text review: %d pinned Go/Lean rows, two native alias checks, mutant rejections %v\n", len(rows), rejected)
}

func observation(num, den, raw, old, rawReuse, compact, app, appOld, appReuse, marshaled, rounded, exact string) string {
	full := num[:strings.IndexByte(num, ':')] + "/" + den[:strings.IndexByte(den, ':')]
	return strings.Join([]string{num, den, wire(raw) + ":" + wire(old) + ":" + rawReuse, full, compact,
		wire(app) + ":" + wire(appOld) + ":" + appReuse, wire(marshaled), rounded, exact}, "|")
}

func wire(s string) string {
	out := make([]string, len(s))
	for i := range len(s) {
		out[i] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(out, ",")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
