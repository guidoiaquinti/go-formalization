package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct{ X, Y, Want string }

func main() {
	cases := []fixture{
		{"same", "same", "first|first"},
		{"ab", "a", "second|first"},
		{"a", "a\x00", "first|second"},
		{"\xff", "\x80", "second|first"},
		{"\x80", "\x7f", "second|first"},
		{"", "\x00", "empty|second"},
		{"z", "", "empty|first"},
		{"", "", "empty|empty"},
	}
	file, err := os.CreateTemp("", "golean-runtime-string-order-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input bytes.Buffer
	for _, c := range cases {
		must(enc.Encode(c))
		fmt.Fprint(&input, len(c.X))
		for _, value := range []byte(c.X + c.Y) {
			fmt.Fprint(&input, " ", value)
		}
		fmt.Fprintln(&input)
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_RUNTIME_STRING_ORDER", file.Name()))
	const data = "difftest/runtime/string-order/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanStringOrder", data+"export_test.go", data+"string_order_test.go"))
	rows := check.LeanRows("godiff-runtime-string-order", len(cases), &input)
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("fixture %d got %q want %q", i, got, cases[i].Want)
		}
	}
	mutations := []struct {
		index  int
		result string
	}{
		{0, "second|first"}, {0, "first|second"},
		{1, "first|first"}, {2, "first|first"},
		{4, "first|second"}, {5, "second|empty"},
	}
	for _, m := range mutations {
		if rows[m.index] == m.result {
			log.Fatalf("fixture %d did not distinguish %q", m.index, m.result)
		}
	}
	fmt.Println("Eight literal string-order cases distinguished six altered outcomes.")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
