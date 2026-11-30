package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Base       int
	Text, Want string
}

func main() {
	rows := []fixture{
		{10, "", "false:EOF:|0:10:0:number has no digits:|-:0:EOF:|-:|-"},
		{0, "08x", "false::48,56,120|0:10:1::56,120|0:10::56,120|-:120|-"},
		{0, "-0x_FF", "true::48,120,95,70,70|0:10:0:number has no digits:45,48,120,95,70,70|-255:16::|-255:|-255"},
		{62, "Zz", "false::90,122|3817:62:2::|3817:62::|3817:|3817"},
		{36, "Zz", "false::90,122|1295:36:2::|1295:36::|1295:|1295"},
		{10, "10_2", "false::49,48,95,50|10:10:2::95,50|10:10::95,50|-:50|-"},
		{0, "1__2x", "false::49,95,95,50,120|12:10:2:'_' must separate successive digits:120|-:10:'_' must separate successive digits:120|-:120|-"},
		{10, "+0", "false::48|0:10:0:number has no digits:43,48|0:10::|0:|0"},
	}
	f, err := os.CreateTemp("", "golean-review-int-grammar-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, r := range rows {
		must(enc.Encode(r))
		fmt.Fprint(&input, r.Base)
		for _, b := range []byte(r.Text) {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_INT_PARSE", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanIntParse", "difftest/math/big/int-parse/testdata/parse_test.go"))
	var counts [5]int
	for i, got := range check.LeanRows("godiff-math-big-int-parse", len(rows), &input) {
		fields, want := strings.Split(got, "|"), strings.Split(rows[i].Want, "|")
		if len(fields) != len(counts) {
			log.Fatalf("row %d got %d fields", i+1, len(fields))
		}
		for j, field := range fields {
			if field != want[j] {
				counts[j]++
				fmt.Printf("row %d field %d: got %q, want %q\n", i+1, j+1, field, want[j])
			}
		}
	}
	fmt.Printf("%d literal integer grammar cases, mismatches %v\n", len(rows), counts)
	if counts != [5]int{} {
		os.Exit(1)
	}
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
