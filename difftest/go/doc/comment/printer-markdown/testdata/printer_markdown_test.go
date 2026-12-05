package comment

import (
	"bufio"
	"bytes"
	"fmt"
	"math/rand/v2"
	"os"
	"reflect"
	"strings"
	"testing"
)

type leanMarkdownDocBlock struct {
	kind                         int
	raw, id                      string
	text                         []inlineNode
	force, panicID, useDefaultID bool
	items                        [][]inlineNode
}

func TestGoLeanDocCommentPrinterMarkdown(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_DOC_COMMENT_PRINTER_MARKDOWN_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	bit := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	field := func(value string) {
		fmt.Fprintf(w, " %d", len(value))
		for i := range len(value) {
			fmt.Fprintf(w, " %d", value[i])
		}
	}
	var encode func([]inlineNode)
	encode = func(nodes []inlineNode) {
		for _, n := range nodes {
			fmt.Fprintf(w, " %d", n.Kind)
			if n.Kind != 5 {
				field(string(n.Value))
			}
			if n.Kind == 3 || n.Kind == 4 {
				encode(n.Body)
			}
		}
		fmt.Fprint(w, " 0")
	}
	run := func(mode, level int, hasDoc, defaultID, poisonLinks bool, blocks []leanMarkdownDocBlock) {
		fmt.Fprintf(w, "%d %d %d %d", mode, bit(hasDoc), level, len(blocks))
		doc := &Doc{}
		byHeading := map[*Heading]leanMarkdownDocBlock{}
		for _, b := range blocks {
			fmt.Fprintf(w, " %d", b.kind)
			var content Block
			switch b.kind {
			case -4:
				content = (*List)(nil)
			case -3:
				content = (*Code)(nil)
			case -2:
				content = (*Heading)(nil)
			case -1:
				content = (*Paragraph)(nil)
			case 0:
				field("<nil>")
			case 1:
				encode(b.text)
				content = &Paragraph{Text: buildInline(b.text)}
			case 2:
				heading := &Heading{Text: buildInline(b.text)}
				content = heading
				byHeading[heading] = b
				id := b.id
				if defaultID || b.useDefaultID {
					id = heading.DefaultID()
				}
				fmt.Fprintf(w, " %d", bit(defaultID || !b.panicID))
				field(id)
				encode(b.text)
			case 3:
				field(b.raw)
				content = &Code{Text: b.raw}
			case 4:
				list := &List{ForceBlankBetween: b.force}
				fmt.Fprintf(w, " %d %d", bit(b.force), len(b.items))
				for i, body := range b.items {
					// Include empty items, bullets, and ordered items in the same fixture.
					fmt.Fprint(w, " 1")
					number := ""
					if i%2 == 1 {
						number = "12"
					}
					field(number)
					item := &ListItem{Number: number}
					count := 1
					if len(body) == 0 {
						count = 0
					} else if i > 0 {
						count = 2
					}
					fmt.Fprintf(w, " %d", count)
					for range count {
						fmt.Fprint(w, " 1")
						encode(body)
						item.Content = append(item.Content, &Paragraph{Text: buildInline(body)})
					}
					list.Items = append(list.Items, item)
				}
				content = list
			}
			doc.Content = append(doc.Content, content)
		}
		if poisonLinks {
			doc.Links = []*LinkDef{nil, {Text: "ignored", URL: "unused", Used: true}}
		}
		if !hasDoc {
			doc = nil
		}
		render := func(reference bool) ([]byte, bool, []*Heading, []*DocLink) {
			var headings []*Heading
			var links []*DocLink
			var p *Printer
			if mode != 0 {
				p = &Printer{HeadingLevel: level, TextPrefix: "unused", TextWidth: -1}
				if !defaultID {
					p.HeadingID = func(h *Heading) string {
						headings = append(headings, h)
						entry, found := byHeading[h]
						if !found {
							t.Fatal("unexpected heading identity")
						}
						if entry.panicID {
							panic("heading fixture")
						}
						if entry.useDefaultID {
							return h.DefaultID()
						}
						return entry.id
					}
				}
				switch mode {
				case 2, 3, 4:
					p.DocLinkURL = func(link *DocLink) string {
						links = append(links, link)
						switch mode {
						case 2:
							return ""
						case 3:
							return "(" + link.Name + ")"
						default:
							panic("link fixture")
						}
					}
				}
			}
			var result []byte
			failed := catch(func() {
				if !reference {
					result = p.Markdown(doc)
					return
				}
				if p == nil || doc == nil {
					panic("invalid fixture operand")
				}
				count := level
				if count <= 0 {
					count = 3
				}
				m := &mdPrinter{Printer: p, headingPrefix: strings.Repeat("#", count) + " "}
				chunks := make([][]byte, 0, len(doc.Content))
				for _, block := range doc.Content {
					var chunk bytes.Buffer
					m.block(&chunk, block)
					chunks = append(chunks, chunk.Bytes())
				}
				if data := bytes.Join(chunks, []byte{'\n'}); len(data) > 0 {
					result = data
				}
			})
			return result, failed, headings, links
		}
		actual, failed, headings, links := render(false)
		expected, expectedFailed, expectedHeadings, expectedLinks := render(true)
		same := func(a, b any) bool { return reflect.DeepEqual(a, b) }
		if failed != expectedFailed || !bytes.Equal(actual, expected) || (actual == nil) != (expected == nil) ||
			!same(headings, expectedHeadings) || !same(links, expectedLinks) {
			t.Fatalf("got %q panic=%v headings=%d links=%d, expected %q panic=%v headings=%d links=%d", actual, failed, len(headings), len(links), expected, expectedFailed, len(expectedHeadings), len(expectedLinks))
		}
		if failed {
			fmt.Fprintln(w, "~panic")
			return
		}
		if actual == nil {
			fmt.Fprintln(w, "~nil")
			return
		}
		fmt.Fprint(w, "~bytes:")
		for i, b := range actual {
			if i > 0 {
				fmt.Fprint(w, ",")
			}
			fmt.Fprint(w, b)
		}
		fmt.Fprintln(w)
	}
	plain := func(value string) []inlineNode { return []inlineNode{{Kind: 1, Value: []byte(value)}} }
	heading := leanMarkdownDocBlock{kind: 2, text: plain("Title"), id: "custom"}
	paragraph := leanMarkdownDocBlock{kind: 1, text: plain("1. item")}
	emptyCode := leanMarkdownDocBlock{kind: 3}
	run(0, 0, true, true, true, nil)
	run(1, 0, false, true, true, nil)
	run(1, 0, true, true, true, nil)
	run(1, 0, true, true, true, []leanMarkdownDocBlock{emptyCode})
	run(1, 0, true, true, true, []leanMarkdownDocBlock{emptyCode, emptyCode})
	run(1, -12, true, true, true, []leanMarkdownDocBlock{heading})
	run(1, 12, true, false, false, []leanMarkdownDocBlock{heading, paragraph})
	run(1, 1, true, false, true, []leanMarkdownDocBlock{emptyCode, heading, emptyCode})
	run(1, 0, true, false, true, []leanMarkdownDocBlock{paragraph, {kind: 2, text: plain("bad"), panicID: true}, heading})
	run(4, 2, true, false, false, []leanMarkdownDocBlock{{kind: 2, text: []inlineNode{{Kind: 4}}}, heading})
	run(1, 45, true, true, true, []leanMarkdownDocBlock{{kind: 4, items: [][]inlineNode{nil, plain("note")}}, heading, {kind: 3, raw: "\ncode\n"}})
	run(1, 2, true, true, true, []leanMarkdownDocBlock{{kind: 0}, {kind: -4}})
	for _, seed := range []uint64{17, 2718, 65537} {
		rng := rand.New(rand.NewPCG(seed, 0))
		fragments := []string{"", " ", "\n", "\t", "\u2002", "+", "-", "*", "#", "1.", "123)", "\x00", "\xff", "[label]", "words"}
		raw := func() string {
			var b strings.Builder
			for range rng.IntN(5) {
				b.WriteString(fragments[rng.IntN(len(fragments))])
			}
			return b.String()
		}
		var generate func(int) []inlineNode
		generate = func(depth int) []inlineNode {
			nodes := make([]inlineNode, rng.IntN(4))
			for i := range nodes {
				k := 1 + rng.IntN(5)
				if depth == 0 && (k == 3 || k == 4) {
					k = 1
				}
				nodes[i].Kind = k
				nodes[i].Value = []byte(raw())
				if k == 3 || k == 4 {
					nodes[i].Body = generate(depth - 1)
				}
			}
			return nodes
		}
		for range 20000 {
			blocks := make([]leanMarkdownDocBlock, rng.IntN(6))
			for i := range blocks {
				b := &blocks[i]
				b.kind = 1 + rng.IntN(4)
				if rng.IntN(8) == 0 {
					b.kind = rng.IntN(5) - 4
				}
				b.raw = raw()
				b.id = raw()
				b.force = rng.IntN(2) == 0
				b.useDefaultID = rng.IntN(5) == 0
				b.panicID = rng.IntN(9) == 0
				if b.kind == 1 || b.kind == 2 {
					b.text = generate(2)
				}
				if b.kind == 4 {
					b.items = make([][]inlineNode, rng.IntN(4))
					for i := range b.items {
						b.items[i] = generate(2)
					}
				}
			}
			run(rng.IntN(5), rng.IntN(21)-10, rng.IntN(14) != 0, rng.IntN(2) == 0, rng.IntN(2) == 0, blocks)
		}
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
}
