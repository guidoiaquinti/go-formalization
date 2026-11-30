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

type options struct {
	Flags          [3]int
	IndentPresent  bool
	Indent, Prefix string
}

type fixture struct {
	A, B options
	Want string
}

func main() {
	rows := []struct {
		fixture
		field       int
		alternative string
	}{
		{fixture{options{}, options{}, "0|2|1|1|9||0"}, 1, "1"},
		{fixture{options{[3]int{1, 1, 2}, true, "", "x"}, options{[3]int{1, 0, 2}, false, "changed", "y"}, "1|1|2|1||120|0"}, 4, "9"},
		{fixture{options{[3]int{2, 1, 0}, true, "\x00", "\xff"}, options{[3]int{2, 1, 0}, true, "\x00", "\xfe"}, "2|1|1|1|0|255|1"}, 6, "0"},
		{fixture{options{[3]int{2, 2, 1}, false, "q", "p"}, options{[3]int{2, 2, 1}, true, "q", "p"}, "2|2|1|1|9|112|0"}, 6, "1"},
		{fixture{options{[3]int{1, 0, 0}, false, "", ""}, options{[3]int{2, 0, 0}, false, "", ""}, "1|2|1|1|9||1"}, 6, "0"},
		{fixture{options{[3]int{1, 1, 1}, true, "q", "p"}, options{[3]int{1, 2, 1}, true, "q", "p"}, "1|1|1|1|113|112|1"}, 6, "0"},
		{fixture{options{}, options{[3]int{0, 0, 2}, false, "", ""}, "0|2|1|1|9||1"}, 6, "0"},
		{fixture{options{[3]int{2, 2, 2}, true, "", "q"}, options{[3]int{2, 2, 2}, true, " ", "q"}, "2|2|2|1||113|1"}, 6, "0"},
	}
	f, err := os.CreateTemp("", "golean-jsonopts-whitespace-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, row := range rows {
		must(enc.Encode(row.fixture))
		fmt.Fprint(&input, 0)
		for _, o := range []options{row.A, row.B} {
			present := 0
			if o.IndentPresent {
				present = 1
			}
			fmt.Fprint(&input, " -2 ", o.Flags[0], " ", o.Flags[1], " ", o.Flags[2], " ", present)
			for _, part := range []string{o.Indent, o.Prefix} {
				fmt.Fprint(&input, " -2")
				for _, b := range []byte(part) {
					fmt.Fprint(&input, " ", b)
				}
			}
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_JSONOPTS_WHITESPACE", f.Name()))
	const dir = "difftest/encoding/json/internal/jsonopts/whitespace/"
	must(check.TestInPackage("encoding/json/internal/jsonopts", "TestGoLeanWhitespaceOptionsIndependent", dir+"testdata/whitespace_test.go", dir+"review/testdata/whitespace_test.go"))
	for i, got := range check.LeanRows("godiff-jsonopts-whitespace", len(rows), &input) {
		row := rows[i]
		if got != row.Want || strings.Split(got, "|")[row.field] == row.alternative {
			log.Fatalf("row %d: got %q, want %q, alternative field %d=%q", i, got, row.Want, row.field, row.alternative)
		}
	}
	log.Printf("%d native and Lean literal rows rejected %d alternatives", len(rows), len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
