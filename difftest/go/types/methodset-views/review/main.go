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
	Present, Mask, Index, Key, Stop int
	Want                            string
}

func textCode(s string) string {
	fields := make([]string, 0, len(s))
	for _, r := range s {
		fields = append(fields, strconv.Itoa(int(r)))
	}
	return strings.Join(fields, ",")
}

func main() {
	const full = "MethodSet {\n\tmethod (T) M()\n\tmethod (T) Z()\n\tmethod (T) a()\n\tmethod (T) a()\n}\n"
	const two = "MethodSet {\n\tmethod (T) a()\n\tmethod (T) a()\n}\n"
	const one = "MethodSet {\n\tmethod (T) Z()\n}\n"
	cases := []fixture{
		{0, 0, 0, 0, 0, "panic|panic|panic|panic|panic"},
		{1, 0, 0, 6, 0, "0|panic|nil||" + textCode("MethodSet {}")},
		{1, 23, 2, 4, 0, "4|3|5|1|" + textCode(full)},
		{1, 20, 1, 3, 5, "2|5|nil|3,5|" + textCode(two)},
		{1, 2, -1, 1, 0, "1|panic|2|2|" + textCode(one)},
	}
	file, err := os.CreateTemp("", "golean-methodset-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	encoder := gob.NewEncoder(file)
	var input bytes.Buffer
	for _, c := range cases {
		must(encoder.Encode(c))
		fmt.Fprintln(&input, c.Present, c.Mask, c.Index, c.Key, c.Stop)
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_METHODSET_VIEWS", file.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanMethodSetViews",
		"difftest/go/types/methodset-views/testdata/methodset_test.go"))
	rows := check.LeanRows("godiff-go-types-methodset-views", len(cases), &input)
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d got %q want %q", i, got, cases[i].Want)
		}
	}
	mutations := []struct {
		row, column int
		result      string
	}{
		{0, 0, "0"},
		{2, 1, "5"},
		{3, 2, "3"},
		{4, 2, "nil"},
		{2, 3, "1,2,3,5"},
		{1, 4, textCode("MethodSet {}\n")},
		{2, 4, textCode(strings.TrimSuffix(full, "\n"))},
	}
	for _, m := range mutations {
		if strings.Split(rows[m.row], "|")[m.column] == m.result {
			log.Fatalf("row %d did not distinguish field %d", m.row, m.column)
		}
	}
	fmt.Println("Five fixed Go and Lean method-set cases distinguished seven altered results.")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
