package comment

import (
	"bufio"
	"bytes"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

type printTextItem struct {
	number     string
	paragraphs []string
}

type printTextBlock struct {
	kind            int
	raw             string
	before, between bool
	items           []*printTextItem
}

type printTextFixture struct {
	present, doc       bool
	width              int
	prefix, codePrefix string
	blocks             []printTextBlock
	links              []*LinkDef
}

func makePrinterTextBlock(f printTextBlock) Block {
	switch f.kind {
	case -1:
		return (*Paragraph)(nil)
	case -2:
		return (*Heading)(nil)
	case -3:
		return (*Code)(nil)
	case -4:
		return (*List)(nil)
	case 1:
		return &Paragraph{Text: []Text{Plain(f.raw)}}
	case 2:
		return &Heading{Text: []Text{Plain(f.raw)}}
	case 3:
		return &Code{Text: f.raw}
	case 4:
		list := &List{ForceBlankBefore: f.before, ForceBlankBetween: f.between}
		for _, raw := range f.items {
			var item *ListItem
			if raw != nil {
				item = &ListItem{Number: raw.number}
				for _, para := range raw.paragraphs {
					item.Content = append(item.Content, &Paragraph{Text: []Text{Plain(para)}})
				}
			}
			list.Items = append(list.Items, item)
		}
		return list
	default:
		return nil
	}
}

func printerTextOutput(out []byte, panicked bool) string {
	if panicked {
		return "panic"
	}
	if out == nil {
		return "nil"
	}
	values := make([]string, len(out))
	for i, b := range out {
		values[i] = strconv.Itoa(int(b))
	}
	return "ok:" + strings.Join(values, ",")
}

func observePrinterText(f printTextFixture) (result string) {
	var printer *Printer
	var doc *Doc
	if f.present {
		printer = &Printer{TextPrefix: f.prefix, TextCodePrefix: f.codePrefix, TextWidth: f.width}
	}
	if f.doc {
		doc = &Doc{Links: f.links}
		for _, raw := range f.blocks {
			doc.Content = append(doc.Content, makePrinterTextBlock(raw))
		}
	}
	defer func() {
		if recover() != nil {
			result = "panic"
		}
	}()
	return printerTextOutput(printer.Text(doc), false)
}

// expectedPrinterText calculates the wrapper's defaults and inter-block
// spacing independently and delegates rendering of an individual block.
func expectedPrinterText(f printTextFixture) (result string) {
	if !f.present || !f.doc {
		return "panic"
	}
	defer func() {
		if recover() != nil {
			result = "panic"
		}
	}()
	width, codePrefix := f.width, f.codePrefix
	if width == 0 {
		width = 80 - utf8.RuneCountInString(f.prefix)
	}
	if codePrefix == "" {
		codePrefix = f.prefix + "\t"
	}
	printer := &textPrinter{prefix: f.prefix, codePrefix: codePrefix, width: width}
	var out bytes.Buffer
	space := func(prefix string) {
		old := strings.TrimRight(out.String()+prefix, " \t")
		out.Reset()
		out.WriteString(old + "\n")
	}
	for i, raw := range f.blocks {
		if i != 0 {
			blank := true
			if raw.kind == -4 {
				return "panic"
			}
			if raw.kind == 4 {
				blank = raw.before || raw.between
				if !blank {
					for _, item := range raw.items {
						if item == nil {
							return "panic"
						}
						if len(item.paragraphs) != 1 {
							blank = true
							break
						}
					}
				}
			}
			if blank {
				space(f.prefix)
			}
		}
		printer.block(&out, makePrinterTextBlock(raw))
	}
	var links []string
	for _, def := range f.links {
		if def == nil {
			return "panic"
		}
		if def.Used {
			links = append(links, "["+def.Text+"]: "+def.URL+"\n")
		}
	}
	if len(links) > 0 {
		space("")
		out.WriteString(strings.Join(links, ""))
	}
	return printerTextOutput(out.Bytes(), false)
}

func TestGoLeanDocCommentPrinterText(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_DOC_COMMENT_PRINTER_TEXT_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	emit := func(f printTextFixture) {
		t.Helper()
		want := expectedPrinterText(f)
		if got := observePrinterText(f); got != want {
			t.Fatalf("profile %+v: got %q, want %q", f, got, want)
		}
		asInt := func(value bool) int {
			if value {
				return 1
			}
			return 0
		}
		fmt.Fprintf(out, "%d %d %d", asInt(f.present), asInt(f.doc), f.width)
		field := func(raw string) {
			fmt.Fprintf(out, " %d", len(raw))
			for i := range len(raw) {
				fmt.Fprintf(out, " %d", raw[i])
			}
		}
		field(f.prefix)
		field(f.codePrefix)
		fmt.Fprint(out, " -9")
		for _, block := range f.blocks {
			fmt.Fprintf(out, " -8 %d", block.kind)
			switch block.kind {
			case 1, 2, 3:
				field(block.raw)
			case 4:
				fmt.Fprintf(out, " %d %d %d", asInt(block.before), asInt(block.between), len(block.items))
				for _, item := range block.items {
					if item == nil {
						fmt.Fprint(out, " 0")
						continue
					}
					fmt.Fprint(out, " 1")
					field(item.number)
					fmt.Fprintf(out, " %d", len(item.paragraphs))
					for _, para := range item.paragraphs {
						field(para)
					}
				}
			}
		}
		fmt.Fprint(out, " -9")
		for _, link := range f.links {
			if link == nil {
				fmt.Fprint(out, " -8 -1")
				continue
			}
			fmt.Fprintf(out, " -8 %d", asInt(link.Used))
			field(link.Text)
			field(link.URL)
		}
		fmt.Fprintf(out, "~%s\n", want)
	}
	para := printTextBlock{kind: 1, raw: "one two three"}
	code := printTextBlock{kind: 3, raw: "code\n\nnext"}
	tight := printTextBlock{kind: 4, items: []*printTextItem{{"1", []string{"one"}}, {"2", []string{"two"}}}}
	loose := printTextBlock{kind: 4, items: []*printTextItem{{"", []string{"one", "two"}}}}
	used := &LinkDef{Text: "used", URL: "https://example.org", Used: true}
	unused := &LinkDef{Text: "unused", URL: "https://example.net"}
	for _, f := range []printTextFixture{
		{}, {present: true}, {doc: true}, {present: true, doc: true},
		{present: true, doc: true, links: []*LinkDef{unused, used, used}},
		{present: true, doc: true, links: []*LinkDef{nil, used}},
		{present: true, doc: true, links: []*LinkDef{used, nil}},
		{present: true, doc: true, blocks: []printTextBlock{para, tight, loose, code}, prefix: "> ", width: 8},
		{present: true, doc: true, blocks: []printTextBlock{para, tight}, prefix: "α ", links: []*LinkDef{used}},
		{present: true, doc: true, blocks: []printTextBlock{{kind: -4}}, links: []*LinkDef{used}},
		{present: true, doc: true, blocks: []printTextBlock{para, {kind: -4}}},
		{present: true, doc: true, blocks: []printTextBlock{{kind: 3}}, links: []*LinkDef{unused}},
		{present: true, doc: true, blocks: []printTextBlock{code}, codePrefix: "C", prefix: "I"},
		{present: true, doc: true, blocks: []printTextBlock{para}, prefix: strings.Repeat("界", 79)},
	} {
		emit(f)
	}
	phrases := []string{"", "plain text", "one two three", "section heading", "α", "\tgo doc", "\xff", "\n", "line\n\nnext", "\u00a0"}
	prefixes := []string{"", " ", "> ", "界", "\t ", "→ "}
	for _, seed := range []uint64{17, 2718, 65537} {
		r := rand.New(rand.NewPCG(seed, 0))
		phrase := func() string { return phrases[r.IntN(len(phrases))] }
		for range 20000 {
			f := printTextFixture{present: r.IntN(15) != 0, doc: r.IntN(15) != 0, width: r.IntN(22) - 2,
				prefix: prefixes[r.IntN(len(prefixes))], codePrefix: prefixes[r.IntN(len(prefixes))]}
			for range r.IntN(6) {
				kind := r.IntN(5)
				if r.IntN(18) == 0 {
					kind = -1 - r.IntN(4)
				}
				block := printTextBlock{kind: kind, raw: phrase(), before: r.IntN(3) == 0, between: r.IntN(3) == 0}
				if kind == 4 {
					for range r.IntN(4) {
						if r.IntN(12) == 0 {
							block.items = append(block.items, nil)
							continue
						}
						item := &printTextItem{number: []string{"", "1", "002"}[r.IntN(3)]}
						for range r.IntN(4) {
							item.paragraphs = append(item.paragraphs, phrase())
						}
						block.items = append(block.items, item)
					}
				}
				f.blocks = append(f.blocks, block)
			}
			for range r.IntN(4) {
				if r.IntN(14) == 0 {
					f.links = append(f.links, nil)
					continue
				}
				f.links = append(f.links, &LinkDef{Text: phrase(), URL: "https://example.org/docs", Used: r.IntN(2) == 0})
			}
			emit(f)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}
