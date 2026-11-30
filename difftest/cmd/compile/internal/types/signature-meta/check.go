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
	V    [6]int
	Want string
}

func oracle(c fixture) string {
	r, p, s, v, i, j := c.V[0], c.V[1], c.V[2], c.V[3], c.V[4], c.V[5]
	total := r + p + s
	slice := func(first, count int) string {
		parts := make([]string, count)
		for i := range parts {
			parts[i] = strconv.Itoa(first + i + 1)
		}
		return fmt.Sprintf("%d:%s", total-first, strings.Join(parts, ","))
	}
	parameter, res := 0, 0
	if p > 0 {
		parameter = r + i + 1
	}
	if s > 0 {
		res = r + p + j + 1
	}
	return strings.Join([]string{slice(0, r), slice(r, p), slice(r+p, s), slice(0, total),
		slice(0, r+p), slice(r, p+s), strconv.Itoa(r), strconv.Itoa(p), strconv.Itoa(s),
		strconv.FormatBool(p > 0 && v != 0), strconv.Itoa(r), strconv.Itoa(parameter), strconv.Itoa(res)}, "|")
}

func main() {
	f, err := os.CreateTemp("", "compiler-type-signature-meta-*")
	must(err)
	defer os.Remove(f.Name())
	defer f.Close()
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	compare := func(rows []fixture) {
		var input bytes.Buffer
		for i := range rows {
			c := &rows[i]
			c.Want = oracle(*c)
			for _, v := range c.V {
				fmt.Fprintf(&input, "%d ", v)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-compiler-type-signature-meta", len(rows), &input) {
			if got != rows[i].Want {
				log.Fatalf("row %+v: Lean %q oracle %q", rows[i], got, rows[i].Want)
			}
			must(enc.Encode(rows[i]))
		}
	}
	var cases []fixture
	for r := range 2 {
		for p := range 9 {
			for s := range 9 {
				for variant := range 2 {
					for i := range max(1, p) {
						for j := range max(1, s) {
							cases = append(cases, fixture{V: [6]int{r, p, s, variant, i, j}})
						}
					}
				}
			}
		}
	}
	for i := 0; i < len(cases); i += 2048 {
		compare(cases[i:min(i+2048, len(cases))])
	}
	fmt.Printf("%d exhaustive signature metadata rows\n", len(cases))
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_COMPILER_SIGNATURE_META", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/types", "TestGoLeanCompilerSignatureMeta", "difftest/cmd/compile/internal/types/signature-meta/testdata/signature_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
