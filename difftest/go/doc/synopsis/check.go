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
	"unicode"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type result struct {
	text     string
	panicked bool
}

type fixture struct {
	pkg  *doc.Package
	name string
}

func (f fixture) parser() *comment.Parser {
	return &comment.Parser{
		LookupPackage: func(name string) (string, bool) {
			if f.pkg == nil {
				panic("package callback on nil receiver")
			}
			return "", name == f.name
		},
		LookupSym: func(recv, name string) bool {
			if f.pkg == nil {
				panic("symbol callback on nil receiver")
			}
			return f.name == "sample" && recv == "" && name == "Thing"
		},
	}
}

func parsed() fixture {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "example.go", "package sample\nvar Thing = 1\n", 0)
	if err != nil {
		log.Fatal(err)
	}
	pkg, err := doc.NewFromFiles(fset, []*ast.File{file}, "example.test/sample")
	if err != nil {
		log.Fatal(err)
	}
	return fixture{pkg, "sample"}
}

func capture(f func() string) (r result) {
	defer func() {
		if recover() != nil {
			r = result{panicked: true}
		}
	}()
	return result{text: f()}
}

// Work with decoded positions instead of a rolling four-rune window.
func sentence(raw string) string {
	type decoded struct {
		r   rune
		pos int
	}
	runes := make([]decoded, 0, len(raw))
	for pos, r := range raw {
		if r == '\r' || r == '\n' || r == '\t' {
			r = ' '
		}
		runes = append(runes, decoded{r, pos})
	}
	for i, entry := range runes {
		if i == 0 {
			continue
		}
		switch runes[i-1].r {
		case '。', '．':
			return raw[:entry.pos]
		case '.':
			if entry.r != ' ' {
				continue
			}
			oneUpper := i >= 2 && unicode.IsUpper(runes[i-2].r) &&
				(i < 3 || !unicode.IsUpper(runes[i-3].r))
			if !oneUpper {
				return raw[:entry.pos]
			}
		}
	}
	return raw
}

func reference(f fixture, raw string, illegal []string) (result, int, string) {
	lower := strings.ToLower(raw)
	for _, prefix := range illegal {
		if strings.HasPrefix(lower, prefix) {
			return result{}, 0, ""
		}
	}
	var document *comment.Doc
	parsed := capture(func() string { document = f.parser().Parse(raw); return "" })
	if parsed.panicked {
		return parsed, 1, ""
	}
	if len(document.Content) == 0 {
		return result{}, 2, ""
	}
	paragraph, ok := document.Content[0].(*comment.Paragraph)
	if !ok {
		return result{}, 3, ""
	}
	printer := comment.Printer{TextWidth: -1}
	visible := string(printer.Text(&comment.Doc{Content: []comment.Block{paragraph}, Links: document.Links}))
	return result{text: strings.TrimSpace(visible)}, 4, visible
}

func field(input *strings.Builder, value string) {
	fmt.Fprintf(input, " %d", len(value))
	for _, b := range []byte(value) {
		fmt.Fprintf(input, " %d", b)
	}
}

func wire(r result) string {
	if r.panicked {
		return "panic"
	}
	var out strings.Builder
	out.WriteString("bytes:")
	for i, b := range []byte(r.text) {
		if i != 0 {
			out.WriteByte(',')
		}
		fmt.Fprint(&out, b)
	}
	return out.String()
}

func main() {
	fixtures := []fixture{{}, {pkg: &doc.Package{}}, parsed()}
	defaultPrefixes := append([]string(nil), doc.IllegalPrefixes...)
	defer func() { doc.IllegalPrefixes = defaultPrefixes }()
	prefixLists := [][]string{defaultPrefixes, nil, {""}, {"skip"}, {"Å"}, {"å"}}
	var input strings.Builder
	var expected []string
	add := func(category, prefixMode int, raw string, literal *string) {
		f := fixtures[category]
		prefixes := prefixLists[prefixMode]
		doc.IllegalPrefixes = prefixes
		first := sentence(raw)
		wantMethod, methodKind, methodBytes := reference(f, first, prefixes)
		wantPlain, plainKind, plainBytes := reference(fixtures[1], first, prefixes)
		gotMethod := capture(func() string { return f.pkg.Synopsis(raw) })
		gotPlain := capture(func() string { return doc.Synopsis(raw) })
		if gotMethod != wantMethod || gotPlain != wantPlain {
			log.Fatalf("case %d/%d %q sentence %q: method=%+v want=%+v, plain=%+v want=%+v",
				category, prefixMode, raw, first, gotMethod, wantMethod, gotPlain, wantPlain)
		}
		if literal != nil && (gotMethod.panicked || gotMethod.text != *literal) {
			log.Fatalf("case %d/%d %q: method=%+v want literal %q", category, prefixMode, raw, gotMethod, *literal)
		}
		fmt.Fprintf(&input, "%d %d %d %d", category, len(prefixes), methodKind, plainKind)
		for _, prefix := range prefixes {
			field(&input, prefix)
		}
		for _, value := range []string{raw, first, methodBytes, plainBytes} {
			field(&input, value)
		}
		input.WriteByte('\n')
		expected = append(expected, wire(gotMethod)+" | "+wire(gotPlain))
	}
	ptr := func(s string) *string { return &s }
	add(1, 0, "", ptr(""))
	add(1, 0, "First. Second", ptr("First."))
	add(1, 0, "A. Name continues. Second", ptr("A. Name continues."))
	add(1, 0, "AB. Name continues", ptr("AB."))
	add(1, 0, "一句。次", ptr("一句。"))
	add(1, 0, "全角．次", ptr("全角．"))
	add(1, 0, "COPYRIGHT Company. ignored", ptr(""))
	add(1, 0, "First\n\nSecond", ptr("First"))
	add(1, 0, "\tcode\n\nText", ptr(""))
	add(1, 0, "One\n two.", ptr("One"))
	add(0, 0, "[Unknown]", nil)
	add(0, 2, "[Unknown]", ptr(""))
	add(2, 0, "[Thing] is present. second", nil)
	add(1, 5, "Ångström. Later", ptr(""))
	add(1, 4, "Ångström. Later", ptr("Ångström."))
	add(1, 0, "Malformed \xff. Later", nil)
	add(1, 0, strings.Repeat("café ", 25)+"goes long.", nil)
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			const alphabet = "abcdefghijklmnopqrstuvwxyz ABCDEFGHIJKLMNOPQRSTUVWXYZ.!?&_*\t\r\n\x00\xff"
			buf := make([]byte, random.IntN(21))
			for j := range buf {
				buf[j] = alphabet[random.IntN(len(alphabet))]
			}
			raw := string(buf)
			switch random.IntN(8) {
			case 0:
				raw = "A. " + raw
			case 1:
				raw = "copyright " + raw
			case 2:
				raw += "。 net"
			case 3:
				raw += " [Thing]"
			case 4:
				raw = "first\n\n" + raw
			case 5:
				raw = "skip " + raw
			case 6:
				raw = "É. " + raw + "\tNext"
			}
			add(random.IntN(len(fixtures)), random.IntN(len(prefixLists)), raw, nil)
		}
	}
	for i, got := range check.LeanRows("godiff-doc-synopsis", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, Go %q", i, got, expected[i])
		}
	}
	fmt.Printf("Package.Synopsis and Synopsis agreed on %d profiles each\n", len(expected))
}
