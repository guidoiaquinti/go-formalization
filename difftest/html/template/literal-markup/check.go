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

var fragments = []string{
	"", "a", "1", "--", "<", "><", ">", "\x00", "\xff", "\xe2\x80", "&lt;", "&", "'", "\"", "=", "\t", "\v", "\u00a0", "☀",
	"TITLE", "HREF", "ONCLICK", "SRCSET", "customURL", "data-href", "data-", "optimum", "zzz09",
	"<b>x</b>", "<script>text</script>", "<style> .class {} </style>", "<textarea>x<y</textarea>",
	"<textarea>a &lt; b</textarea>", "<textarea>a < b</textarea>", "<textarea>a < b < c</textarea>",
	"<title> a &amp; b </title>", "<meta content='a > b'>", "a <3 b", "<div title='1>2'>x",
	"<div title=\"a>\">hi </div>", "<!-- content -->", "<!--", "-->", "<img alt=joined>",
	"<", "</body", "</body>", "<div invalid<token", "x<div a='", "x<div a=\v>",
	"<SCRIPT>one</sCrIpT />end", "<script>unclosed", "a <script>x</scriptX>y</script> z", "<hr />",
	"\ufdcf", "\ufdd0", "\ufdef", "\ufdf0", "\uffef", "\ufff0", "\ufffd", "\ufffe", "\uffff", "\U0001fffe",
}

func main() {
	var cases []fixture
	for op := range 7 {
		for kind := range 8 {
			for style := range 4 {
				for _, s := range fragments {
					cases = append(cases, fixture{Op: op, Kind: kind, Style: style, Data: []byte(s)})
				}
				for b := 0; b < 256; b++ {
					if style == 0 || b%3 == kind%3 {
						cases = append(cases, fixture{Op: op, Kind: kind, Style: style, Data: []byte{byte(b)}})
					}
				}
			}
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			c := fixture{Op: i % 7, Kind: r.Intn(8), Style: r.Intn(4)}
			if i%5 == 0 {
				c.Data = make([]byte, r.Intn(64))
				r.Read(c.Data)
			} else {
				for range 1 + r.Intn(6) {
					c.Data = append(c.Data, fragments[r.Intn(len(fragments))]...)
				}
			}
			cases = append(cases, c)
		}
	}
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprintf(&input, "%d %d %d", c.Op, c.Kind, c.Style)
		for _, v := range c.Data {
			fmt.Fprint(&input, " ", v)
		}
		input.WriteByte('\n')
	}
	for i, row := range check.LeanRows("godiff-html-template-literal-markup", len(cases), &input) {
		cases[i].Want = row
	}
	f, err := os.CreateTemp("", "html-template-literal-markup-*.gob")
	must(err)
	defer os.Remove(f.Name())
	must(gob.NewEncoder(f).Encode(cases))
	must(f.Close())
	must(os.Setenv("GOLEAN_HTML_LITERAL_MARKUP", f.Name()))
	must(check.TestInPackage("html/template", "TestGoLeanLiteralMarkup",
		"difftest/html/template/literal-markup/testdata/literal_markup_test.go"))
	fmt.Printf("%d HTML markup observations, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
