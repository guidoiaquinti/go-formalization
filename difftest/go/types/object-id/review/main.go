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
	P, Q         int
	Name, Lookup string
	Fold         bool
	Want         string
}

func octets(text string) string {
	fields := make([]string, len(text))
	for i := range fields {
		fields[i] = strconv.Itoa(int(text[i]))
	}
	return strings.Join(fields, ",")
}
func expected(exported bool, id string, sameID, samePackage bool) string {
	return fmt.Sprintf("%t|%s|%t|%s|%t|%t", exported, octets(id), exported, octets(id), sameID, samePackage)
}

func main() {
	rows := []fixture{
		{2, 4, "K", "k", true, expected(true, "K", true, false)},
		{2, 4, "ǅ", "ǅ", false, expected(false, "alpha/a.ǅ", false, false)},
		{2, 3, "aA", "aA", false, expected(false, "alpha/a.aA", true, true)},
		{0, 1, "x", "x", false, expected(false, "_.x", false, false)},
		{1, 0, "x", "x", true, expected(false, "_.x", true, false)},
		{4, 2, "\xff", "�", true, expected(false, "beta/b.\xff", true, false)},
		{2, 4, "Ω", "Ω", false, expected(true, "Ω", true, false)},
	}
	file, err := os.CreateTemp("", "golean-object-id-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	encoder := gob.NewEncoder(file)
	var input bytes.Buffer
	for _, c := range rows {
		fold := 0
		if c.Fold {
			fold = 1
		}
		fmt.Fprint(&input, c.P, " ", c.Q, " ", fold, " ", len(c.Name))
		for _, b := range []byte(c.Name + c.Lookup) {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
		must(encoder.Encode(c))
	}
	must(file.Close())
	got := check.LeanRows("godiff-go-types-object-id", len(rows), &input)
	for i, result := range got {
		if result != rows[i].Want {
			log.Fatalf("row %d got %q, want %q", i, result, rows[i].Want)
		}
	}
	mutations := []struct {
		row, col int
		wrong    string
	}{
		{0, 0, "false"}, // ASCII-only uppercase
		{3, 1, octets(".x")},
		{1, 2, "true"}, // admit titlecase
		{2, 2, "true"}, // inspect later runes
		{5, 3, octets("beta/b.�")},
		{0, 4, "false"}, // require equal package for fold
		{5, 4, "false"}, // compare malformed spelling by bytes in fold mode
		{3, 5, "true"},  // equate nil package and empty path
		{2, 5, "false"}, // compare package identity
	}
	for _, m := range mutations {
		if strings.Split(got[m.row], "|")[m.col] == m.wrong {
			log.Fatalf("row %d field %d accepted %q", m.row, m.col, m.wrong)
		}
	}
	must(os.Setenv("GOLEAN_OBJECT_ID", file.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanObjectID", "difftest/go/types/object-id/testdata/object_id_test.go"))
	fmt.Printf("Object IDs: %d fixed Go and Lean fixtures rejected %d altered outputs\n", len(rows), len(mutations))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
