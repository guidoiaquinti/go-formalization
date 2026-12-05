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

type leanCommentNode struct {
	kind     int
	raw      string
	children []leanCommentNode
}

func leanCommentInput(w *bufio.Writer, nodes []leanCommentNode) []Text {
	var out []Text
	for _, n := range nodes {
		fmt.Fprintf(w, " %d", n.kind)
		switch n.kind {
		case 1, 2:
			fmt.Fprintf(w, " %d", len(n.raw))
			for i := range len(n.raw) {
				fmt.Fprintf(w, " %d", n.raw[i])
			}
			if n.kind == 1 {
				out = append(out, Plain(n.raw))
			} else {
				out = append(out, Italic(n.raw))
			}
		case 3, 4, 5:
			body := leanCommentInput(w, n.children)
			if n.kind == 5 {
				out = append(out, &DocLink{Text: body})
			} else {
				out = append(out, &Link{Auto: n.kind == 3, Text: body})
			}
		case 6:
			out = append(out, (*Link)(nil))
		case 7:
			out = append(out, (*DocLink)(nil))
		case 8:
			out = append(out, nil)
		}
	}
	fmt.Fprint(w, " 0")
	return out
}

func leanCommentExpected(nodes []leanCommentNode, pad string) (string, bool) {
	var b strings.Builder
	for _, n := range nodes {
		switch n.kind {
		case 1, 2:
			b.WriteString(strings.ReplaceAll(n.raw, "\n", "\n"+pad))
		case 3, 4, 5:
			body, failed := leanCommentExpected(n.children, pad)
			if n.kind != 3 {
				b.WriteByte('[')
			}
			b.WriteString(body)
			if failed {
				return b.String(), true
			}
			if n.kind != 3 {
				b.WriteByte(']')
			}
		case 6:
			return b.String(), true
		case 7:
			return b.String() + "[", true
		}
	}
	return b.String(), false
}

type leanCommentBlockFallback struct{}

func (*leanCommentBlockFallback) block() {}

type leanBlockParagraph struct {
	kind  int
	nodes []leanCommentNode
}

type leanBlockItem struct {
	number     string
	paragraphs []leanBlockParagraph
}

type leanCommentBlockProfile struct {
	tag   int
	text  []leanCommentNode
	data  string
	force bool
	items []*leanBlockItem
}

func (b leanCommentBlockProfile) render() (string, bool) {
	switch b.tag {
	case -1, -3, -4:
		return "", true
	case -2:
		return "# ", true
	case 0, 5:
		return "?" + b.data, false
	case 1, 2:
		suffix, panicked := leanCommentExpected(b.text, "")
		if b.tag == 2 {
			suffix = "# " + suffix
		}
		if !panicked {
			suffix += "\n"
		}
		return suffix, panicked
	case 3:
		var out strings.Builder
		if b.data != "" {
			for _, line := range strings.Split(strings.TrimSuffix(b.data, "\n"), "\n") {
				if line != "" {
					out.WriteByte('\t')
					out.WriteString(line)
				}
				out.WriteByte('\n')
			}
		}
		return out.String(), false
	default:
		loose := b.force
		if !loose {
			for _, item := range b.items {
				if item == nil {
					return "", true
				}
				if len(item.paragraphs) != 1 {
					loose = true
					break
				}
			}
		}
		var out strings.Builder
		for i, item := range b.items {
			if i > 0 && loose {
				out.WriteByte('\n')
			}
			out.WriteByte(' ')
			if item == nil {
				return out.String(), true
			}
			if item.number == "" {
				out.WriteString(" - ")
			} else {
				out.WriteString(item.number + ". ")
			}
			for j, para := range item.paragraphs {
				if j > 0 {
					out.WriteString("\n    ")
				}
				if para.kind != 1 {
					return out.String(), true
				}
				text, panic := leanCommentExpected(para.nodes, "    ")
				out.WriteString(text)
				if panic {
					return out.String(), true
				}
				out.WriteByte('\n')
			}
		}
		return out.String(), false
	}
}

func TestGoLeanDocCommentCommentPrinterBlock(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_DOC_COMMENT_COMMENT_PRINTER_BLOCK_ROWS"))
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
	field := func(s string) {
		fmt.Fprintf(w, " %d", len(s))
		for i := range len(s) {
			fmt.Fprintf(w, " %d", s[i])
		}
	}
	block := func(profile leanCommentBlockProfile) Block {
		fmt.Fprintf(w, " %d", profile.tag)
		switch profile.tag {
		case -1:
			return (*Paragraph)(nil)
		case -2:
			return (*Heading)(nil)
		case -3:
			return (*Code)(nil)
		case -4:
			return (*List)(nil)
		case 0:
			field(profile.data)
			return nil
		case 5:
			field(profile.data)
			return (*leanCommentBlockFallback)(nil)
		case 1:
			return &Paragraph{Text: leanCommentInput(w, profile.text)}
		case 2:
			return &Heading{Text: leanCommentInput(w, profile.text)}
		case 3:
			field(profile.data)
			return &Code{Text: profile.data}
		default:
			fmt.Fprintf(w, " %d %d", bit(profile.force), len(profile.items))
			list := &List{ForceBlankBetween: profile.force}
			for _, item := range profile.items {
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
					fmt.Fprintf(w, " %d", para.kind)
					switch para.kind {
					case 1:
						current.Content = append(current.Content, &Paragraph{Text: leanCommentInput(w, para.nodes)})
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
	run := func(receiver, buffer, unread bool, prefix string, profile leanCommentBlockProfile) {
		fmt.Fprintf(w, "%d %d %d", bit(receiver), bit(buffer), bit(unread))
		field(prefix)
		x := block(profile)
		var p *commentPrinter
		if receiver {
			p = new(commentPrinter)
		}
		var out *bytes.Buffer
		if buffer {
			out = new(bytes.Buffer)
			if unread {
				out.WriteByte('!')
			}
			out.WriteString(prefix)
			if unread {
				if _, err := out.ReadByte(); err != nil {
					t.Fatal(err)
				}
			}
		}
		failed := func() (failed bool) {
			defer func() { failed = recover() != nil }()
			p.block(out, x)
			return
		}()
		suffix, wantFailed := profile.render()
		if !buffer {
			wantFailed = wantFailed || suffix != ""
		}
		if failed != wantFailed {
			t.Fatalf("tag=%d panic=%v, expected %v", profile.tag, failed, wantFailed)
		}
		status := "ok"
		if failed {
			status = "panic"
		}
		if out == nil {
			fmt.Fprintf(w, "~%s:nil\n", status)
			return
		}
		actual := out.String()
		canUnread := out.UnreadByte() == nil
		if actual != prefix+suffix || canUnread != (unread && suffix == "") {
			t.Fatalf("tag=%d got %q unread=%v, expected %q unread=%v", profile.tag, actual, canUnread, prefix+suffix, unread && suffix == "")
		}
		fmt.Fprintf(w, "~%s:%d:", status, bit(canUnread))
		for i := range len(actual) {
			if i > 0 {
				fmt.Fprint(w, ",")
			}
			fmt.Fprint(w, actual[i])
		}
		fmt.Fprintln(w)
	}
	a := leanBlockParagraph{kind: 1, nodes: []leanCommentNode{{kind: 1, raw: "a\nb"}}}
	malformed := leanBlockParagraph{kind: 2}
	fallback := "*comment.leanCommentBlockFallback"
	run(false, true, true, "prefix", leanCommentBlockProfile{tag: 0, data: "<nil>"})
	run(false, true, true, "prefix", leanCommentBlockProfile{tag: 5, data: fallback})
	run(false, true, true, "prefix", leanCommentBlockProfile{tag: -1})
	run(false, true, true, "prefix", leanCommentBlockProfile{tag: -2})
	run(false, true, true, "prefix", leanCommentBlockProfile{tag: -3})
	run(false, true, true, "prefix", leanCommentBlockProfile{tag: -4})
	run(false, false, false, "", leanCommentBlockProfile{tag: 3})
	run(false, true, false, "", leanCommentBlockProfile{tag: 3, data: "\n\xff\n\nend"})
	run(false, true, true, "prefix", leanCommentBlockProfile{tag: 2, text: []leanCommentNode{{kind: 7}}})
	run(true, true, true, "", leanCommentBlockProfile{tag: 4, items: []*leanBlockItem{{paragraphs: []leanBlockParagraph{a}}, nil}})
	run(true, true, false, "", leanCommentBlockProfile{tag: 4, force: true, items: []*leanBlockItem{{paragraphs: []leanBlockParagraph{a}}, nil}})
	run(true, true, false, "", leanCommentBlockProfile{tag: 4, items: []*leanBlockItem{{number: "31", paragraphs: []leanBlockParagraph{a, a, malformed}}}})
	for _, seed := range []uint64{17, 2718, 65537} {
		rng := rand.New(rand.NewPCG(seed, 0))
		raw := func() string {
			b := make([]byte, rng.IntN(10))
			for i := range b {
				if rng.IntN(5) == 0 {
					b[i] = '\n'
				} else {
					b[i] = byte(rng.Uint32())
				}
			}
			return string(b)
		}
		var generate func(int) []leanCommentNode
		generate = func(depth int) []leanCommentNode {
			nodes := make([]leanCommentNode, rng.IntN(4))
			for i := range nodes {
				k := 1 + rng.IntN(8)
				if depth == 0 && k >= 3 && k <= 5 {
					k = 1
				}
				nodes[i].kind = k
				if k <= 2 {
					nodes[i].raw = raw()
				}
				if k >= 3 && k <= 5 {
					nodes[i].children = generate(depth - 1)
				}
			}
			return nodes
		}
		for range 20000 {
			profile := leanCommentBlockProfile{tag: rng.IntN(10) - 4, force: rng.IntN(2) == 0}
			switch profile.tag {
			case 0:
				profile.data = "<nil>"
			case 5:
				profile.data = fallback
			case 3:
				profile.data = raw()
			case 1, 2:
				profile.text = generate(2)
			case 4:
				profile.items = make([]*leanBlockItem, rng.IntN(5))
				for i := range profile.items {
					if rng.IntN(7) == 0 {
						continue
					}
					item := &leanBlockItem{paragraphs: make([]leanBlockParagraph, rng.IntN(4))}
					if rng.IntN(2) == 0 {
						item.number = raw()
					}
					for j := range item.paragraphs {
						kind := 1
						if rng.IntN(5) == 0 {
							kind = rng.IntN(4)
						}
						item.paragraphs[j] = leanBlockParagraph{kind, generate(2)}
					}
					profile.items[i] = item
				}
			}
			run(rng.IntN(2) == 0, rng.IntN(4) != 0, rng.IntN(2) == 0, raw(), profile)
		}
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
}
