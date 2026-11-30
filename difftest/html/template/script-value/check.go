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
	Mode   int
	Number int64
	Data   []byte
	Want   string
}

func main() {
	fragments := []string{"", "0", "true", "1.5", "<", ">", "&", "\"a\"", "雪", "😀", "\u2028", "\u2029",
		"\xff", "\x00", "\xe2\x80", "two words", "\n", "<ScRIPT", "</sCrIpT", "<ſcript", "</ſcript", "<!--", "*/"}
	var cases []fixture
	for mode := range 11 {
		for _, raw := range fragments {
			for _, n := range []int64{-9223372036854775808, -15, -1, 0, 1, 2, 9223372036854775807} {
				cases = append(cases, fixture{Mode: mode, Number: n, Data: []byte(raw)})
			}
		}
		for b := range 256 {
			cases = append(cases, fixture{Mode: mode, Number: int64(b), Data: []byte{byte(b)}})
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			c := fixture{Mode: i % 11, Number: int64(r.Uint64())}
			if i%5 == 0 {
				c.Data = make([]byte, r.Intn(49))
				r.Read(c.Data)
			} else {
				for range 1 + r.Intn(5) {
					c.Data = append(c.Data, fragments[r.Intn(len(fragments))]...)
				}
			}
			cases = append(cases, c)
		}
	}
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprintf(&input, "%d %d", c.Mode, c.Number)
		for _, b := range c.Data {
			fmt.Fprint(&input, " ", b)
		}
		input.WriteByte('\n')
	}
	for i, row := range check.LeanRows("godiff-html-template-script-value", len(cases), &input) {
		cases[i].Want = row
	}
	f, err := os.CreateTemp("", "template-script-value-*.gob")
	must(err)
	defer os.Remove(f.Name())
	must(gob.NewEncoder(f).Encode(cases))
	must(f.Close())
	must(os.Setenv("GOLEAN_HTML_SCRIPT_VALUE", f.Name()))
	must(check.TestInPackage("html/template", "TestGoLeanScriptValue",
		"difftest/html/template/script-value/testdata/script_value_test.go",
		"difftest/html/template/literal-markup/testdata/literal_markup_test.go"))
	fmt.Printf("%d JavaScript value observations, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
