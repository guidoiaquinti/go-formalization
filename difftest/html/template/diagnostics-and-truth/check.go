package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Kind, Variant, Code, Line, Number, Node, Format   int
	Name, Prefix, Description, Suffix, TreeName, Want string
}

func main() {
	var cases []fixture
	for kind := range 26 {
		for variant := range 8 {
			for node := range 2 {
				for format := range 4 {
					for i, line := range []int{0, 1, -1, math.MinInt, math.MaxInt} {
						name := []string{"", "x", "\x00\xff", "☀", "n\n"}[(kind+variant+i)%5]
						prefix := []string{"", "abc", "☀\nabc", "a\n\nb", "\x00\xff\n", "\r\n中"}[(kind+variant+node+i)%6]
						cases = append(cases, fixture{Kind: kind, Variant: variant, Code: kind - 1, Line: line, Number: -line,
							Node: node, Format: format, Name: name, Prefix: prefix, Description: "des%\x00", Suffix: "tail☀", TreeName: name})
					}
				}
			}
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		raw := func() string {
			data := make([]byte, random.Intn(12))
			_, err := random.Read(data)
			must(err)
			return string(data)
		}
		for i := range 20_000 {
			prefix := raw()
			prefix = string(bytes.ReplaceAll([]byte(prefix), []byte{'{'}, []byte{'z'}))
			line := random.Intn(32) - 16
			if i%3 == 0 {
				line = 0
			}
			cases = append(cases, fixture{Kind: random.Intn(26), Variant: random.Intn(8), Code: random.Intn(100) - 50,
				Line: line, Number: int(random.Uint64()), Node: random.Intn(2), Format: random.Intn(4), Name: raw(),
				Prefix: prefix, Description: raw(), Suffix: raw(), TreeName: raw()})
		}
	}
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d %d %d %d", c.Kind, c.Variant, c.Code, c.Line, c.Number, c.Node, c.Format,
			len(c.Name), len(c.Prefix), len(c.Description), len(c.Suffix))
		raw := c.Name + c.Prefix + c.Description + c.Suffix + c.TreeName
		for i := range len(raw) {
			fmt.Fprintf(&input, " %d", raw[i])
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-template-diagnostics-truth")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-html-template-diagnostics-and-truth", len(cases), &input) {
		c := cases[i]
		c.Want = lean
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_HTML_DIAGNOSTICS_TRUTH", file.Name()))
	must(check.TestInPackage("html/template", "TestGoLeanDiagnosticsAndTruth",
		"difftest/html/template/diagnostics-and-truth/testdata/diagnostics_truth_test.go"))
	fmt.Printf("%d diagnostic and truth cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
