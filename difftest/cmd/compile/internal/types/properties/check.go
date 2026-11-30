package main

import (
	"bufio"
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
	Tag, Kind, Second, Results int
	Want                       string
}

func main() {
	f, err := os.CreateTemp("", "golean-compiler-properties-")
	must(err)
	defer os.Remove(f.Name())
	out := bufio.NewWriter(f)
	enc := gob.NewEncoder(out)
	var rows []fixture
	var input bytes.Buffer
	for tag := range 14 {
		for kind := range 37 {
			for second := range 4 {
				for results := range 8 {
					c := fixture{tag, kind, second, results, ""}
					c.Want = oracle(c)
					rows = append(rows, c)
					fmt.Fprintln(&input, tag, kind, second, results)
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-compiler-type-properties", len(rows), &input) {
		c := rows[i]
		if got != c.Want {
			log.Fatalf("row %d %+v: got %q expected %q", i, c, got, c.Want)
		}
		must(enc.Encode(c))
	}
	fmt.Printf("%d finite type properties rows\n", len(rows))
	must(out.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_COMPILER_TYPE_PROPERTIES", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/types", "TestGoLeanCompilerTypeProperties", "difftest/cmd/compile/internal/types/properties/testdata/properties_test.go"))
}

func oracle(c fixture) string {
	if c.Tag == 0 {
		return "-|-|-|-|-|-|-|false"
	}
	props := [8]bool{}
	switch c.Tag {
	case 1:
		props[0] = true
	case 2:
		props[1] = true
	case 3:
		props[2] = true
	case 8:
		props[5] = true
	case 9:
		props[3] = true
	case 10:
		props[4] = true
	case 11, 12:
		props[7] = true
	case 13:
		switch c.Kind {
		case 35:
			props[3] = true
		case 36:
			props[4] = true
		case 17, 18, 22, 23, 28:
			props[6] = true
		case 29, 30:
			props[7] = true
		}
	}
	if props[3] {
		props[0] = c.Second == 0
	}
	if props[4] {
		final := [8]bool{false, true, false, false, true, false, false, true}
		props[0] = final[c.Results]
	}
	v := make([]string, len(props))
	for i, p := range props {
		v[i] = strconv.FormatBool(p)
	}
	return strings.Join(v, "|")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
