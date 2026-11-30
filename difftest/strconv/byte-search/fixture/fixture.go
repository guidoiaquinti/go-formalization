package fixture

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type Case struct {
	Input []byte
	Key   byte
	Index int
}

func Compare(cases []Case) {
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprint(&input, c.Key)
		for _, b := range c.Input {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}
	for i, got := range check.LeanRows("godiff-strconv-byte-search", len(cases), &input) {
		c := cases[i]
		if want := fmt.Sprintf("%d %t", c.Index, c.Index >= 0); got != want {
			log.Fatalf("Lean search %x for %#02x = %s, want %s", c.Input, c.Key, got, want)
		}
	}
}

func CompareNative(cases []Case) {
	file, err := os.CreateTemp("", "strconv-byte-search-")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	encode := json.NewEncoder(writer)
	for _, c := range cases {
		must(encode.Encode(c))
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_STRCONV_BYTE_SEARCH", file.Name()))
	const testdata = "difftest/strconv/byte-search/testdata/"
	must(check.TestInPackage("strconv", "TestGoLeanByteSearch", testdata+"export_test.go", testdata+"byte_search_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
