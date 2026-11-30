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
	Op, Kind, Style, Left, Right int
	Data                         []byte
	Want                         string
}

var fragments = []string{
	"", "0", "a", "a0", "\t", "\n", "\r\n", "\f", "\v", " ", "\u00a0", "\x00", "\xff", "\xe2\x80", "☀", "é", "🙂",
	"\"", "\"a", "\\", "\\a", "a\\x", "<", "'>=", " ", "A-B", "--", "blue", "10px", "25%", "rgba(", "#888", "#", "snow",
	"expression", "Expression", "e x p r e s s i o n", "moz-binding", "moz_binding", "moZbINDINg",
	"\\65xpression", "\\0031 px", "\\000061", "\\D800", "\\110000", "\\a\r\n", "\\>", "\\t", "\\ffff",
	"https://host/A", "HTTPS://host/a b", "http://host/a%20b", "mailto:x@y", "ftp://host/image",
	"/a,b%20c", "//host/a?q=1#part", "relative.jpg", "\timage.webp 2x", "image.png 33w", "image 2.0x",
	"image.png 1x, image2.png 2x", ",,,", "image.png é", "image\x00 3w", "%z", "a%zz", "u:v/x", "u/v:x",
}

func main() {
	var cases []fixture
	for op := range 4 {
		for kind := range 8 {
			for style := range 4 {
				for _, s := range fragments {
					cases = append(cases, fixture{Op: op, Kind: kind, Style: style, Right: len(s), Data: []byte(s)})
				}
				for b := 0; b < 256; b++ {
					s := []byte{byte(b), 'a'}
					cases = append(cases, fixture{Op: op, Kind: kind, Style: style, Right: len(s), Data: s})
				}
			}
		}
	}
	for _, s := range []string{"", " a,b\t2x", "https://u:1/a 3x", "\x00"} {
		for left := -1; left <= len(s)+1; left++ {
			for right := -1; right <= len(s)+1; right++ {
				cases = append(cases, fixture{Style: 1, Left: left, Right: right, Data: []byte(s)})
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
			if c.Op == 0 {
				c.Left = r.Intn(len(c.Data) + 1)
				c.Right = c.Left + r.Intn(len(c.Data)-c.Left+1)
			}
			cases = append(cases, c)
		}
	}
	var in bytes.Buffer
	for _, c := range cases {
		fmt.Fprintf(&in, "%d %d %d %d %d", c.Op, c.Kind, c.Style, c.Left, c.Right)
		for _, v := range c.Data {
			fmt.Fprint(&in, " ", v)
		}
		in.WriteByte('\n')
	}
	for i, row := range check.LeanRows("godiff-html-template-resource-escaping", len(cases), &in) {
		cases[i].Want = row
	}
	f, err := os.CreateTemp("", "html-template-resource-escaping-*.gob")
	must(err)
	defer os.Remove(f.Name())
	must(gob.NewEncoder(f).Encode(cases))
	must(f.Close())
	must(os.Setenv("GOLEAN_HTML_RESOURCE_ESCAPE", f.Name()))
	must(check.TestInPackage("html/template", "TestGoLeanResourceEscaping",
		"difftest/html/template/resource-escaping/testdata/resource_test.go",
		"difftest/html/template/literal-markup/testdata/literal_markup_test.go"))
	fmt.Printf("%d CSS and srcset observations, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
