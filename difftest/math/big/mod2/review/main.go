package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	N                         uint
	X, Y, Trunc, Diff, Shared string
}

func main() {
	rows := []struct {
		fixture
		wrong string
	}{
		{fixture{0, "9", "3", "0", "0", "0"}, "9|6|0"},
		{fixture{1, "2", "1", "0", "1", "2"}, "0|1|0"},
		{fixture{3, "8", "3", "0", "5", "8"}, "0|3|8"},
		{fixture{3, "11", "3", "3", "0", "0"}, "3|8|0"},
		{fixture{3, "3", "17", "3", "2", "0"}, "3|0|0"},
		{fixture{64, "18446744073709551616", "1", "0", "18446744073709551615", "0"}, "18446744073709551616|18446744073709551615|0"},
		{fixture{65, "18446744073709551616", "36893488147419103231", "18446744073709551616", "18446744073709551617", "0"}, "0|1|0"},
		{fixture{65, "36893488147419103232", "0", "0", "0", "36893488147419103232"}, "0|0|0"},
		{fixture{65, "36893488147419103247", "73786976294838206467", "15", "12", "36893488147419103232"}, "15|0|36893488147419103232"},
		{fixture{65, "55340232221128654855", "0", "18446744073709551623", "18446744073709551623", "0"}, "18446744073709551623|18446744073709551623|36893488147419103232"},
		{fixture{65, "340282366920938463463374607431768211456", "0", "0", "0", "0"}, "0|0|36893488147419103232"},
	}
	f, err := os.CreateTemp("", "golean-big-mod2-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, row := range rows {
		must(enc.Encode(row.fixture))
		fmt.Fprintln(&input, strconv.IntSize, row.N, row.X, row.Y)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_BIG_MOD2", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanMod2Independent",
		"difftest/math/big/mod2/testdata/mod2_test.go",
		"difftest/math/big/mod2/review/testdata/alias_test.go"))
	for i, got := range check.LeanRows("godiff-math-big-mod2", len(rows), &input) {
		want := rows[i].Trunc + "|" + rows[i].Diff + "|" + rows[i].Shared
		if got != want || got == rows[i].wrong {
			log.Fatalf("row %d: got %q, want %q, alternative %q", i, got, want, rows[i].wrong)
		}
	}
	log.Printf("%d exact comparisons rejected %d alternatives, with additional direct dirty-receiver and shared-input cases",
		len(rows), len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
