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
	X, Y, Candidate int
	Want            string
}

func main() {
	rows := []struct {
		fixture
		reject string
	}{
		{fixture{0, 1, 0, "∅|false|1,0|0|false|true|-"}, "∅|false|1,0|1|false|false|-"},
		{fixture{2, 1, 5, "𝓤|true|2,0|1|true|true|-"}, "~𝓤|false|1,0|2|true|true|-"},
		{fixture{7, 9, 3, "byte|true|7,0|7|true|true|false"}, "uint8|false|7,9|0|false|false|true"},
		{fixture{11, 15, 6, "p.A|true|11,0|11|true|true|false"}, "p.A|false|11,15|0|false|false|true"},
		{fixture{11, 4, 0, "p.A|false|4,0|11|false|true|false"}, "p.A|false|11,0|4|true|false|false"},
		{fixture{4, 11, 4, "~int|false|4,0|11|true|false|false"}, "~int|false|11,0|4|false|true|false"},
		{fixture{12, 4, 4, "~p.A|false|12,0|12|false|true|false"}, "~p.A|false|12,0|12|true|true|false"},
		{fixture{17, 19, 8, "*int|true|17,0|17|true|true|false"}, "*int|false|17,19|0|false|false|true"},
		{fixture{17, 21, 8, "*int|false|17,21|0|true|false|true"}, "*int|true|17,0|17|true|true|false"},
		{fixture{3, 5, 1, "int|false|3,5|0|false|false|true"}, "int|false|5,3|0|false|false|true"},
	}
	f, err := os.CreateTemp("", "golean-term-algebra-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	must(enc.Encode(len(rows)))
	var input bytes.Buffer
	for _, r := range rows {
		must(enc.Encode(r.fixture))
		fmt.Fprintln(&input, r.X, r.Y, r.Candidate)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TERM_ALGEBRA", f.Name()))
	must(os.Setenv("GOLEAN_TERM_ALGEBRA_COUNT", strconv.Itoa(len(rows))))
	must(check.TestInPackage("go/types", "TestGoLeanTermAlgebra", "difftest/go/types/term-algebra/testdata/algebra_test.go"))
	for i, got := range check.LeanRows("godiff-go-types-term-algebra", len(rows), &input) {
		r := rows[i]
		if got != r.Want || got == r.reject {
			log.Fatalf("row %d: Lean %q, want %q, reject %q", i, got, r.Want, r.reject)
		}
	}
	fmt.Printf("%d literal term controls rejected %d altered outcomes\n", len(rows), len(rows))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
