package main

import (
	"fmt"
	"go/ast"
	"go/doc"
	"go/doc/comment"
	"go/parser"
	"go/token"
	"log"
	"math/rand/v2"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type result struct {
	data     []byte
	panicked bool
}

type fixture struct {
	pkg                       *doc.Package
	name, alias, path, symbol string
}

func (f fixture) parser() *comment.Parser {
	return &comment.Parser{
		LookupPackage: func(name string) (string, bool) {
			if f.pkg == nil {
				panic("package callback on nil receiver")
			}
			if f.alias != "" && name == f.alias {
				return f.path, true
			}
			return "", name == f.name
		},
		LookupSym: func(recv, name string) bool {
			if f.pkg == nil {
				panic("symbol callback on nil receiver")
			}
			return f.symbol != "" && recv == "" && name == f.symbol
		},
	}
}

func parsed(name, alias, path, symbol string) fixture {
	fset := token.NewFileSet()
	source := fmt.Sprintf("package %s\nimport %s %q\nvar %s = %s.New\n", name, alias, path, symbol, alias)
	file, err := parser.ParseFile(fset, "example.go", source, 0)
	if err != nil {
		log.Fatal(err)
	}
	pkg, err := doc.NewFromFiles(fset, []*ast.File{file}, "example.test/"+name)
	if err != nil {
		log.Fatal(err)
	}
	return fixture{pkg, name, alias, path, symbol}
}

func capture(f func() []byte) (r result) {
	defer func() {
		if recover() != nil {
			r = result{panicked: true}
		}
	}()
	return result{data: f()}
}

func reference(f fixture, raw string) (bool, [3]result) {
	var document *comment.Doc
	parsed := capture(func() []byte {
		document = f.parser().Parse(raw)
		return nil
	})
	if parsed.panicked {
		return false, [3]result{parsed, parsed, parsed}
	}
	var p comment.Printer
	return true, [3]result{
		capture(func() []byte { return p.HTML(document) }),
		capture(func() []byte { return p.Markdown(document) }),
		capture(func() []byte { return p.Text(document) }),
	}
}

func flag(ok bool) int {
	if ok {
		return 1
	}
	return 0
}

func field(input *strings.Builder, value []byte) {
	fmt.Fprintf(input, " %d", len(value))
	for _, b := range value {
		fmt.Fprintf(input, " %d", b)
	}
}

func wire(r result) string {
	if r.panicked {
		return "panic"
	}
	var out strings.Builder
	out.WriteString("bytes:")
	for i, b := range r.data {
		if i != 0 {
			out.WriteByte(',')
		}
		fmt.Fprint(&out, b)
	}
	return out.String()
}

func main() {
	fixtures := []fixture{
		{},
		{pkg: &doc.Package{}},
		parsed("one", "aliasone", "example.test/import-one", "One"),
		parsed("two", "aliastwo", "example.test/import-two", "Two"),
	}
	var input strings.Builder
	var expected []string
	add := func(category int, raw string, literal *[3]string) {
		f := fixtures[category]
		pkg := f.pkg
		got := [3]result{
			capture(func() []byte { return pkg.HTML(raw) }),
			capture(func() []byte { return pkg.Markdown(raw) }),
			capture(func() []byte { return pkg.Text(raw) }),
		}
		parses, want := reference(f, raw)
		for i, actual := range got {
			if actual.panicked != want[i].panicked || string(actual.data) != string(want[i].data) {
				log.Fatalf("category %d format %d on %q: wrapper=%q panic=%t, want=%q panic=%t",
					category, i, raw, actual.data, actual.panicked, want[i].data, want[i].panicked)
			}
			if literal != nil && (actual.panicked || string(actual.data) != (*literal)[i]) {
				log.Fatalf("category %d format %d on %q: wrapper=%q panic=%t, want literal=%q",
					category, i, raw, actual.data, actual.panicked, (*literal)[i])
			}
		}
		fmt.Fprintf(&input, "%d %d %d %d %d", category, flag(parses), flag(!want[0].panicked),
			flag(!want[1].panicked), flag(!want[2].panicked))
		field(&input, []byte(raw))
		for _, r := range want {
			field(&input, r.data)
		}
		input.WriteByte('\n')
		expected = append(expected, strings.Join([]string{wire(got[0]), wire(got[1]), wire(got[2])}, " | "))
	}
	add(1, "", &[3]string{"", "", ""})
	add(0, "Plain text.", &[3]string{"<p>Plain text.\n", "Plain text.\n", "Plain text.\n"})
	add(1, "Plain & text.", &[3]string{"<p>Plain &amp; text.\n", "Plain & text.\n", "Plain & text.\n"})
	add(1, "Plain *words* and _text_.", &[3]string{"<p>Plain *words* and _text_.\n", "Plain \\*words\\* and \\_text\\_.\n", "Plain *words* and _text_.\n"})
	add(1, "first\n\n\tx := 1\n\nlast", &[3]string{"<p>first\n<pre>x := 1\n</pre>\n<p>last\n", "first\n\n\tx := 1\n\nlast\n", "first\n\n\tx := 1\n\nlast\n"})
	add(1, "first\n\nsecond", &[3]string{"<p>first\n<p>second\n", "first\n\nsecond\n", "first\n\nsecond\n"})
	add(0, "[Unknown]", nil)
	add(0, "[missing.T]", nil)
	add(2, "[One] [Two] [aliasone.Type] [aliastwo.Type]", nil)
	add(3, "[One] [Two] [aliasone.Type] [aliastwo.Type]", nil)
	add(1, "# Heading\n\n- first\n- second", nil)
	add(1, strings.Repeat("café ", 25), nil)
	add(2, "arbitrary bytes \xff\x00\xc3\n", nil)
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			const alphabet = "abcdefghijklmnopqrstuvwxyz ABCDEFGHIJKLMNOPQRSTUVWXYZ.!?&_*\t\n\x00\xff"
			buf := make([]byte, random.IntN(21))
			for j := range buf {
				buf[j] = alphabet[random.IntN(len(alphabet))]
			}
			raw := string(buf)
			switch random.IntN(7) {
			case 0:
				raw = "# Title\n\n" + raw
			case 1:
				raw = "lead\n\n\t" + raw
			case 2:
				raw += " [One] [Two]"
			case 3:
				raw += " [aliasone.Type] [aliastwo.Type]"
			case 4:
				raw = "- first\n- " + raw
			case 5:
				raw += " café λ"
			}
			add(random.IntN(len(fixtures)), raw, nil)
		}
	}
	for i, got := range check.LeanRows("godiff-doc-package-render", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("observed profile %d: Lean %q, Go %q", i, got, expected[i])
		}
	}
	fmt.Printf("Package.HTML, Package.Markdown and Package.Text agreed on %d profiles each\n", len(expected))
}
