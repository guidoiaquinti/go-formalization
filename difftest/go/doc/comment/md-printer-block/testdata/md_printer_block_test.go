package comment

import (
	"bufio"
	"bytes"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

type leanMarkdownBlockFallback struct{}

func (*leanMarkdownBlockFallback) block() {}

func leanExpectedMarkdownBlock(p *mdPrinter, out *bytes.Buffer, block Block) {
	switch x := block.(type) {
	case *Paragraph:
		p.text(out, x.Text)
		out.WriteByte('\n')
	case *Heading:
		out.WriteString(p.headingPrefix)
		p.text(out, x.Text)
		id := p.HeadingID(x)
		if id != "" {
			fmt.Fprintf(out, " {#%s}", id)
		}
		out.WriteByte('\n')
	case *Code:
		if x.Text == "" {
			return
		}
		lines := strings.Split(strings.TrimSuffix(x.Text, "\n"), "\n")
		for _, line := range lines {
			if line != "" {
				out.WriteString("\t" + line)
			}
			out.WriteByte('\n')
		}
	case *List:
		loose := x.ForceBlankBetween
		if !loose {
			for _, item := range x.Items {
				if len(item.Content) != 1 {
					loose = true
					break
				}
			}
		}
		for i, item := range x.Items {
			if i > 0 && loose {
				out.WriteByte('\n')
			}
			marker := "  - "
			if item.Number != "" {
				marker = " " + item.Number + ". "
			}
			out.WriteString(marker)
			for j, content := range item.Content {
				if j > 0 {
					out.WriteString("\n    ")
				}
				p.text(out, content.(*Paragraph).Text)
				out.WriteByte('\n')
			}
		}
	default:
		fmt.Fprintf(out, "?%T", x)
	}
}

type leanMarkdownParagraph struct {
	tag  int
	text []inlineNode
}
type leanMarkdownItem struct {
	number     string
	paragraphs []leanMarkdownParagraph
}
type leanMarkdownProfile struct {
	tag            int
	id, raw        string
	idPanic, force bool
	text           []inlineNode
	items          []*leanMarkdownItem
}

func TestGoLeanDocCommentMDPrinterBlock(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_DOC_COMMENT_MD_PRINTER_BLOCK_ROWS"))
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
	makeBlock := func(b leanMarkdownProfile, mode int) Block {
		fmt.Fprintf(w, " %d", b.tag)
		switch b.tag {
		case -4:
			return (*List)(nil)
		case -3:
			return (*Code)(nil)
		case -2:
			return (*Heading)(nil)
		case -1:
			return (*Paragraph)(nil)
		case 0:
			field("<nil>")
			return nil
		case 5:
			field("*comment.leanMarkdownBlockFallback")
			return (*leanMarkdownBlockFallback)(nil)
		case 1:
			encode(b.text)
			return &Paragraph{Text: buildInline(b.text)}
		case 2:
			fmt.Fprintf(w, " %d", bit(!b.idPanic && mode != 5))
			field(b.id)
			encode(b.text)
			return &Heading{Text: buildInline(b.text)}
		case 3:
			field(b.raw)
			return &Code{Text: b.raw}
		default:
			fmt.Fprintf(w, " %d %d", bit(b.force), len(b.items))
			list := &List{ForceBlankBetween: b.force}
			for _, item := range b.items {
				if item == nil {
					fmt.Fprint(w, " 0")
					list.Items = append(list.Items, nil)
					continue
				}
				fmt.Fprint(w, " 1")
				field(item.number)
				fmt.Fprintf(w, " %d", len(item.paragraphs))
				current := &ListItem{Number: item.number}
				for _, para := range item.paragraphs {
					fmt.Fprintf(w, " %d", para.tag)
					switch para.tag {
					case 1:
						encode(para.text)
						current.Content = append(current.Content, &Paragraph{Text: buildInline(para.text)})
					case 2:
						current.Content = append(current.Content, (*Paragraph)(nil))
					case 3:
						current.Content = append(current.Content, &Heading{})
					default:
						current.Content = append(current.Content, nil)
					}
				}
				list.Items = append(list.Items, current)
			}
			return list
		}
	}
	start := func(buffer *bytes.Buffer, initial string, unread bool) {
		if unread {
			buffer.WriteByte('!')
		}
		buffer.WriteString(initial)
		if unread {
			if _, err := buffer.ReadByte(); err != nil {
				t.Fatal(err)
			}
		}
	}
	renderBuffer := func(buffer *bytes.Buffer) string {
		if buffer == nil {
			return "nil"
		}
		value := buffer.String()
		var b strings.Builder
		fmt.Fprintf(&b, "%d:", bit(buffer.UnreadByte() == nil))
		for i := range len(value) {
			if i > 0 {
				b.WriteByte(',')
			}
			fmt.Fprint(&b, value[i])
		}
		return b.String()
	}
	run := func(mode, outMode int, unread, scratchUnread bool, initial, scratch, lead string, b leanMarkdownProfile) {
		fmt.Fprintf(w, "%d %d %d %d", mode, outMode, bit(unread), bit(scratchUnread))
		field(initial)
		field(scratch)
		field(lead)
		input := makeBlock(b, mode)
		observe := func(reference bool) (string, int) {
			calls := 0
			var p *mdPrinter
			if mode != 0 {
				p = &mdPrinter{headingPrefix: lead}
				if mode != 5 {
					p.Printer = new(Printer)
					p.HeadingID = func(h *Heading) string {
						calls++
						if h != input {
							t.Fatal("heading callback identity differs")
						}
						if b.idPanic {
							panic("heading fixture")
						}
						return b.id
					}
					switch mode {
					case 2:
						p.DocLinkURL = func(*DocLink) string { return "" }
					case 3:
						p.DocLinkURL = func(d *DocLink) string { return "(" + d.Name + ")" }
					case 4:
						p.DocLinkURL = func(*DocLink) string { panic("inline fixture") }
					}
				}
				start(&p.raw, scratch, scratchUnread)
			}
			var out *bytes.Buffer
			if outMode == 1 {
				out = new(bytes.Buffer)
				start(out, initial, unread)
			}
			if outMode == 2 && p != nil {
				out = &p.raw
			}
			failed := catch(func() {
				if reference {
					leanExpectedMarkdownBlock(p, out, input)
				} else {
					p.block(out, input)
				}
			})
			status := "ok"
			if failed {
				status = "panic"
			}
			rawWire := "nil"
			if p != nil {
				rawWire = renderBuffer(&p.raw)
			}
			outWire := rawWire
			if outMode != 2 {
				outWire = renderBuffer(out)
			}
			return status + "|" + rawWire + "|" + outWire, calls
		}
		actual, calls := observe(false)
		expected, expectedCalls := observe(true)
		if actual != expected || calls != expectedCalls {
			t.Fatalf("tag=%d mode=%d out=%d got %q calls=%d want %q calls=%d", b.tag, mode, outMode, actual, calls, expected, expectedCalls)
		}
		fmt.Fprintf(w, "~%s\n", actual)
	}
	plain := func(value string) []inlineNode { return []inlineNode{{Kind: 1, Value: []byte(value)}} }
	para := leanMarkdownParagraph{tag: 1, text: plain("12. item")}
	run(0, 1, true, true, "prior", "scratch", "", leanMarkdownProfile{tag: 0})
	run(0, 1, true, true, "prior", "scratch", "", leanMarkdownProfile{tag: 5})
	run(0, 1, true, true, "prior", "scratch", "", leanMarkdownProfile{tag: 3, raw: "\n\xff\nlast"})
	run(1, 1, true, true, "prior", "scratch", "", leanMarkdownProfile{tag: -2})
	run(1, 1, true, true, "prior", "scratch", "## ", leanMarkdownProfile{tag: 2, text: plain("# title"), id: "custom"})
	run(1, 1, true, true, "prior", "scratch", "## ", leanMarkdownProfile{tag: 2, text: plain("# title"), idPanic: true})
	run(5, 1, false, true, "prior", "scratch", "## ", leanMarkdownProfile{tag: 2, text: plain("title")})
	run(1, 0, false, false, "", "", "", leanMarkdownProfile{tag: 1, text: plain("   ")})
	run(1, 2, true, true, "", "scratch", "", leanMarkdownProfile{tag: 4, items: []*leanMarkdownItem{{number: "7", paragraphs: []leanMarkdownParagraph{para, para}}, nil}})
	run(1, 1, true, true, "prior", "scratch", "", leanMarkdownProfile{tag: 4, force: true, items: []*leanMarkdownItem{{paragraphs: []leanMarkdownParagraph{para}}, nil}})
	run(1, 1, true, true, "prior", "scratch", "", leanMarkdownProfile{tag: 4, items: []*leanMarkdownItem{{paragraphs: []leanMarkdownParagraph{para, {tag: 3}}}}})
	run(4, 1, true, true, "prior", "scratch", "# ", leanMarkdownProfile{tag: 2, text: []inlineNode{{Kind: 4}}})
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
			b := leanMarkdownProfile{tag: rng.IntN(10) - 4, id: raw(), raw: raw(), idPanic: rng.IntN(4) == 0, force: rng.IntN(2) == 0}
			if b.tag == 1 || b.tag == 2 {
				b.text = generate(2)
			}
			if b.tag == 4 {
				b.items = make([]*leanMarkdownItem, rng.IntN(4))
				for j := range b.items {
					if rng.IntN(7) == 0 {
						continue
					}
					item := &leanMarkdownItem{number: raw(), paragraphs: make([]leanMarkdownParagraph, rng.IntN(4))}
					for i := range item.paragraphs {
						tag := 1
						if rng.IntN(5) == 0 {
							tag = rng.IntN(4)
						}
						item.paragraphs[i] = leanMarkdownParagraph{tag, generate(1)}
					}
					b.items[j] = item
				}
			}
			run(rng.IntN(6), rng.IntN(3), rng.IntN(2) == 0, rng.IntN(2) == 0, raw(), raw(), raw(), b)
		}
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
}
