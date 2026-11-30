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
	Rune, Binary, Separators, Fault, FailUnread int
	Input, Want                                 string
}

func main() {
	cases := []struct {
		fixture
		altered string
	}{
		{fixture{',', 0, 1, -1, 0, "e_9223372036854775808!", "9223372036854775807:10:3:21:22:1|false"}, "9223372036854775807:10:2:21:22:1|false"},
		{fixture{'/', 1, 1, -1, 0, "p+3_", "3:2:2:4:5:0|true"}, "3:2:0:4:5:0|true"},
		{fixture{'.', 0, 0, -1, 1, "p9", "0:10:0:1:1:1|true"}, "0:10:4:1:1:1|true"},
		{fixture{'E', 0, 0, -1, 1, "e12!", "12:10:0:4:4:1|true"}, "12:10:4:4:4:1|true"},
		{fixture{'é', 1, 1, 0, 0, "p-2", "0:10:4:0:1:0|false"}, "0:2:4:0:1:0|false"},
		{fixture{'９', 0, 1, 21, 0, "e_9223372036854775808!", "0:10:4:21:22:0|false"}, "9223372036854775807:10:3:21:22:0|false"},
		{fixture{'p', 0, 0, -1, 0, "", "0:10:0:0:1:0|false"}, "0:10:0:0:1:0|true"},
	}
	literalCount := len(cases)
	// Reject both missing members and added ASCII characters using an
	// independently written whitelist. Supplement with Unicode boundaries.
	for runeID := -1; runeID <= 128; runeID++ {
		accept := strings.ContainsRune("+-./0123456789Ee", rune(runeID))
		want := "0:10:0:0:1:0|" + strconv.FormatBool(accept)
		mutant := "0:10:0:0:1:0|" + strconv.FormatBool(!accept)
		cases = append(cases, struct {
			fixture
			altered string
		}{fixture{runeID, 0, 0, -1, 0, "", want}, mutant})
	}
	file, err := os.CreateTemp("", "go-lean-exponent-scanner-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input strings.Builder
	for _, c := range cases {
		fmt.Fprint(&input, c.Rune, " ", c.Binary, " ", c.Separators, " ", c.Fault, " ", c.FailUnread)
		for _, b := range []byte(c.Input) {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
		must(enc.Encode(c.fixture))
	}
	must(file.Close())
	for i, got := range check.LeanRows("godiff-math-big-exponent-scanner", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].Want {
			log.Fatalf("fixture %d: Lean %q, want %q", i, got, cases[i].Want)
		}
		if got == cases[i].altered {
			log.Fatalf("fixture %d: altered observation survived", i)
		}
	}
	must(os.Setenv("GOLEAN_BIG_EXPONENT_SCANNER", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanExponentScanner", "difftest/math/big/exponent-scanner/testdata/scanner_test.go"))
	fmt.Printf("passed %d literal scanner cases and %d rune fixtures; rejected %d altered observations\n", literalCount, len(cases)-literalCount, len(cases))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
