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

func cells(raw string, asRunes bool) string {
	var parts []string
	if asRunes {
		for _, r := range raw {
			parts = append(parts, strconv.Itoa(int(r)))
		}
	} else {
		for i := range len(raw) {
			parts = append(parts, strconv.Itoa(int(raw[i])))
		}
	}
	return strings.Join(parts, ",")
}

func main() {
	long := strings.Repeat("é", 71)
	cut := "\"" + strings.Repeat("é", 68) + "..."
	atLimit := strings.Repeat("q", 70)
	cases := []struct {
		a, b, c, prefix                        string
		exact, short, re, im, reExact, imExact string
	}{
		{"a", "b", "c", "P", `"abc"`, `"abc"`, `"a"`, `"bc"`, `"a"`, `"bc"`},
		{"\xff", "\n", "\"", "", `"\xff\n\""`, `"\xff\n\""`, `"\xff"`, `"\n\""`, `"\xff"`, `"\n\""`},
		{atLimit, "", "", "!", "\"" + atLimit + "\"", "\"" + atLimit + "\"", "\"" + atLimit + "\"", `""`, "\"" + atLimit + "\"", `""`},
		{long, "", "!", "P", "\"" + long + "!\"", cut, cut, `"!"`, "\"" + long + "\"", `"!"`},
	}
	var input bytes.Buffer
	f, err := os.CreateTemp("", "constant-display-review-*")
	must(err)
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	var wants []string
	for _, c := range cases {
		a, b, d, p := cells(c.a, false), cells(c.b, false), cells(c.c, false), cells(c.prefix, false)
		parts := []string{a, b, d, p, cells(c.exact, true), cells(c.re, true), cells(c.im, true), cells(c.reExact, true), cells(c.imExact, true)}
		fmt.Fprintln(&input, strings.Join(strings.Fields(strings.ReplaceAll(strings.Join(parts, ",1114112,"), ",", " ")), " "))
		want := strings.Join([]string{strings.Join([]string{d, b, a}, ";"), strings.Join([]string{p, d, b, a}, ";"),
			cells(c.short, true), cells(c.exact, true), cells("("+c.re+" + "+c.im+"i)", true),
			cells("("+c.reExact+" + "+c.imExact+"i)", true)}, "|")
		must(enc.Encode(struct {
			A, B, C, Prefix []byte
			Want            string
		}{[]byte(c.a), []byte(c.b), []byte(c.c), []byte(c.prefix), want}))
		wants = append(wants, want)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_CONSTANT_DISPLAY_ROWS", f.Name()))
	must(check.TestInPackage("go/constant", "TestGoLeanConstantDisplay", "difftest/go/constant/display/testdata/display_test.go"))
	rows := check.LeanRows("godiff-go-constant-display", len(cases), &input)
	for i, got := range rows {
		if got != wants[i] {
			log.Fatalf("row %d: got %q, want %q", i, got, wants[i])
		}
	}
	for _, m := range []struct {
		row, column int
		wrong       string
	}{
		{0, 0, "97;98;99"},
		{0, 1, "99;98;97;80"},
		{3, 2, cells(cases[3].exact, true)},
		{3, 3, cells(cut, true)},
		{0, 4, cells(`("a" + "bc")`, true)},
		{3, 5, cells("("+cut+` + "!"i)`, true)},
	} {
		if strings.Split(rows[m.row], "|")[m.column] == m.wrong {
			log.Fatalf("row %d column %d accepted mutant", m.row, m.column)
		}
	}
	fmt.Println("Four literal Go and Lean fixtures reject six incorrect observations.")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
