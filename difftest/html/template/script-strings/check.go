package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Op, Kind, Style int
	Data            []byte
	Want            string
}

var fragments = []string{"", "a", "a0", "10", "/", "<", ">", "&", "$", "+", "{}",
	"\x00", "\xff", "\xe2\x80", "\u2028", "\u2029", "😀", "雪", "()[]*?^|.-", "\\", "`", "\t\n\r\f",
	"\\n", "\\u0061", "plain text", "a/b", "a.b", "a--b", "\u0085"}

func main() {
	var cases []fixture
	for op := range 4 {
		for kind := range 8 {
			for style := range 4 {
				for _, s := range fragments {
					cases = append(cases, fixture{Op: op, Kind: kind, Style: style, Data: []byte(s)})
				}
				for b := 0; b < 256; b++ {
					s := []byte{byte(b), 'a'}
					cases = append(cases, fixture{Op: op, Kind: kind, Style: style, Data: s})
				}
			}
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			c := fixture{Op: i % 4, Kind: r.Intn(8), Style: r.Intn(4)}
			if i%5 == 0 {
				c.Data = make([]byte, r.Intn(128))
				r.Read(c.Data)
			} else {
				for range 1 + r.Intn(6) {
					c.Data = append(c.Data, fragments[r.Intn(len(fragments))]...)
				}
			}
			cases = append(cases, c)
		}
	}
	var in bytes.Buffer
	for _, c := range cases {
		fmt.Fprintf(&in, "%d %d %d", c.Op, c.Kind, c.Style)
		for _, v := range c.Data {
			fmt.Fprint(&in, " ", v)
		}
		in.WriteByte('\n')
	}
	for i, row := range check.LeanRows("godiff-html-template-script-strings", len(cases), &in) {
		cases[i].Want = row
	}
	f, err := os.CreateTemp("", "html-template-script-strings-*.gob")
	must(err)
	defer os.Remove(f.Name())
	must(gob.NewEncoder(f).Encode(cases))
	must(f.Close())
	must(os.Setenv("GOLEAN_HTML_SCRIPT_STRINGS", f.Name()))
	must(check.TestInPackage("html/template", "TestGoLeanScriptStrings",
		"difftest/html/template/script-strings/testdata/script_strings_test.go",
		"difftest/html/template/literal-markup/testdata/literal_markup_test.go"))
	fmt.Printf("%d JavaScript string observations, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
