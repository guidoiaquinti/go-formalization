package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Input    []byte
	Min, Max int
	Want     string
}

func main() {
	cases := []fixture{
		{nil, 0, 168, "panic|panic|bad|bad|bad|bad"},
		{[]byte("GMT+00x"), 0, 168, "0|6|6|71,77,84:43,48,48,120|bad|bad"},
		{[]byte("GMT+24"), 0, 168, "0|3|3|71,77,84:43,50,52|bad|bad"},
		{[]byte("ABCDETF"), 0, 168, "0|3|bad|65,66,67,68,69,84,70:|bad|bad"},
		{[]byte("WITA;"), 0, 168, "0|3|4|87,73,84,65,59:|bad|bad"},
		{[]byte("<\xff>9"), 0, 168, "0|3|bad|255:57|bad|bad"},
		{[]byte("018x"), 19, 23, "0|3|bad|bad|bad|64800:120"},
		{[]byte("018x"), 18, 23, "0|3|bad|bad|18:120|64800:120"},
		{[]byte("-168:59:58!"), 0, 168, "0|3|bad|bad|bad|-608398:33"},
		{[]byte("4:60"), 0, 168, "0|3|bad|bad|4:58,54,48|bad"},
		{[]byte("+00字"), 0, 168, "3|3|3|bad|bad|0:229,173,151"},
	}
	file, err := os.CreateTemp("", "time-zone-lexical-review-*")
	must(err)
	defer os.Remove(file.Name())
	enc := json.NewEncoder(file)
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprint(&input, strconv.IntSize, " ", c.Min, " ", c.Max)
		for _, b := range c.Input {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
		must(enc.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_TIME_ZONE_LEXICAL", file.Name()))
	must(check.TestInPackage("time", "TestGoLeanZoneLexical", "difftest/time/zone-lexical/testdata/export_test.go", "difftest/time/zone-lexical/testdata/zone_test.go"))
	rows := check.LeanRows("godiff-time-zone-lexical", len(cases), &input)
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d: got %q, want %q", i, got, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, col int
		wrong    string
	}{
		{0, 0, "0"}, {0, 1, "3"}, {1, 1, "3"}, {2, 1, "6"}, {3, 2, "5"}, {4, 2, "bad"},
		{5, 3, "239,191,189:57"}, {6, 4, "18:120"}, {7, 4, "bad"}, {8, 5, "-608340:33"},
		{9, 5, "18000:"}, {10, 0, "0"},
	} {
		if strings.Split(rows[m.row], "|")[m.col] == m.wrong {
			log.Fatalf("row %d column %d accepted mutant", m.row, m.col)
		}
	}
	fmt.Println("Eleven pinned Go and Lean fixtures reject twelve incorrect observations.")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
