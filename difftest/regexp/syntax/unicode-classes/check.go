package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
	"github.com/guidoiaquinti/go-formalization/difftest/internal/regexpfixture"
)

type fixture struct {
	Registry          bool
	Name, Input, Want string
	Flags             int
}

func main() {
	catalog, err := os.CreateTemp("", "golean-unicode-catalog")
	must(err)
	defer os.Remove(catalog.Name())
	defer catalog.Close()
	names, err := regexpfixture.WriteRegistry(catalog)
	must(err)
	must(catalog.Close())
	cases := []fixture{{Registry: true}}
	for _, name := range names {
		for _, decorated := range []string{name, strings.ToLower(name), "- " + strings.ReplaceAll(strings.ToUpper(name), "_", " -") + " _"} {
			for _, lead := range []string{`\p`, `\P`} {
				for _, negate := range []string{"", "^"} {
					for _, flags := range []int{2, 3} {
						cases = append(cases, fixture{Name: decorated, Input: lead + "{" + negate + decorated + "}tail", Flags: flags})
					}
				}
			}
		}
	}
	for _, prefix := range []string{"", `\`, `\p`, `\P`, `\pL`, `\Pl`, `\p{L`, `\p{}`, `\P{^}`, `\p{Assigned}`,
		`\p{ascii}next`, `\p{Han}rest`, `\pé`, "\\p\x80", "\\p{a\xff}", "\\p{a\xff", "\\p{Han}\xff", "\\Q{Han}"} {
		for flags := range 4 {
			cases = append(cases, fixture{Name: prefix, Input: prefix, Flags: flags})
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			raw := make([]byte, random.Intn(21))
			_, err := random.Read(raw)
			must(err)
			name := string(raw)
			if i%40 == 0 {
				name = names[random.Intn(len(names))]
			}
			input := "\\p{" + name
			if i%4 != 0 {
				input += "}suffix"
			}
			if i%11 == 0 {
				input = string(raw)
			}
			cases = append(cases, fixture{Name: name, Input: input, Flags: random.Intn(4)})
		}
	}
	file, err := os.CreateTemp("", "golean-unicode-class-fixtures")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for start := 0; start < len(cases); start += 1000 {
		block := cases[start:min(start+1000, len(cases))]
		var input bytes.Buffer
		for _, c := range block {
			if c.Registry {
				input.WriteString("0\n")
				continue
			}
			fmt.Fprintf(&input, "1 %d %d", c.Flags, len(c.Name))
			raw := c.Name + c.Input
			for i := range len(raw) {
				fmt.Fprintf(&input, " %d", raw[i])
			}
			input.WriteByte('\n')
		}
		for i, lean := range check.LeanRows("godiff-regexp-unicode-classes", len(block), &input, catalog.Name()) {
			c := block[i]
			c.Want = lean
			must(encoder.Encode(c))
		}
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_REGEXP_UNICODE_CLASSES", file.Name()))
	must(check.TestInPackage("regexp/syntax", "TestGoLeanUnicodeClasses",
		"difftest/regexp/syntax/unicode-classes/testdata/unicode_classes_test.go"))
	fmt.Printf("%d Unicode class cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
