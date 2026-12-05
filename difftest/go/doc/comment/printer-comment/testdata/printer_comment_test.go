package comment

import (
	"bufio"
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
	before bool
	tag    int
	text   []leanCommentNode
	data   string
	force  bool
	items  []*leanBlockItem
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

func TestGoLeanDocCommentPrinterComment(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_DOC_COMMENT_PRINTER_COMMENT_ROWS"))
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
			list := &List{ForceBlankBetween: profile.force, ForceBlankBefore: profile.before}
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
	expected := func(profiles []leanCommentBlockProfile, definitions []*LinkDef) (string, bool) {
		parts := make([]string, 0, len(profiles)+2)
		for i, profile := range profiles {
			if i > 0 {
				blank := profile.tag != 4 || profile.before || profile.force
				if !blank {
					for _, item := range profile.items {
						if item == nil {
							return "", true
						}
						if len(item.paragraphs) != 1 {
							blank = true
							break
						}
					}
				}
				if blank {
					parts = append(parts, "\n")
				}
			}
			rendered, failed := profile.render()
			if failed {
				return "", true
			}
			parts = append(parts, rendered)
		}
		var used, unused []string
		for _, definition := range definitions {
			if definition == nil {
				return "", true
			}
			line := fmt.Sprintf("[%s]: %s\n", definition.Text, definition.URL)
			if definition.Used {
				used = append(used, line)
			} else {
				unused = append(unused, line)
			}
		}
		for _, group := range [][]string{used, unused} {
			if len(group) > 0 {
				parts = append(parts, "\n", strings.Join(group, ""))
			}
		}
		return strings.Join(parts, ""), false
	}
	run := func(receiver, docPresent bool, profiles []leanCommentBlockProfile, definitions []*LinkDef) {
		fmt.Fprintf(w, "%d %d %d", bit(receiver), bit(docPresent), len(profiles))
		doc := &Doc{}
		for _, profile := range profiles {
			fmt.Fprintf(w, " %d", bit(profile.before))
			doc.Content = append(doc.Content, block(profile))
		}
		fmt.Fprintf(w, " %d", len(definitions))
		for _, definition := range definitions {
			if definition == nil {
				fmt.Fprint(w, " -1")
				continue
			}
			fmt.Fprintf(w, " %d", bit(definition.Used))
			field(definition.Text)
			field(definition.URL)
		}
		doc.Links = definitions
		if !docPresent {
			doc = nil
		}
		var printer *Printer
		if receiver {
			printer = &Printer{TextPrefix: "unused", TextWidth: -1}
		}
		var actual []byte
		failed := func() (failed bool) {
			defer func() { failed = recover() != nil }()
			actual = printer.Comment(doc)
			return
		}()
		want, wantFailed := expected(profiles, definitions)
		if !docPresent {
			wantFailed = true
		}
		if failed != wantFailed || !failed && (string(actual) != want || (actual == nil) != (want == "")) {
			t.Fatalf("got %q panic=%v, expected %q panic=%v, blocks=%+v", actual, failed, want, wantFailed, profiles)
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
	p := leanCommentBlockProfile{tag: 1, text: []leanCommentNode{{kind: 1, raw: "paragraph"}}}
	a := leanBlockParagraph{kind: 1, nodes: []leanCommentNode{{kind: 1, raw: "one\ntwo"}}}
	narrow := leanCommentBlockProfile{tag: 4, items: []*leanBlockItem{{paragraphs: []leanBlockParagraph{a}}}}
	wide := narrow
	wide.before = true
	u1 := &LinkDef{Text: "same", URL: "first", Used: true}
	u2 := &LinkDef{Text: "same", URL: "second", Used: true}
	n1 := &LinkDef{Text: "unused", URL: "first"}
	n2 := &LinkDef{URL: "second"}
	run(false, false, nil, nil)
	run(false, true, nil, nil)
	run(true, true, []leanCommentBlockProfile{{tag: 3}}, nil)
	run(true, true, nil, []*LinkDef{n1, u1, n2, u2})
	run(false, true, nil, []*LinkDef{n1, n2})
	run(true, true, nil, []*LinkDef{u1, u2})
	run(false, true, []leanCommentBlockProfile{p, narrow}, []*LinkDef{n1, u1})
	run(false, true, []leanCommentBlockProfile{p, wide}, nil)
	run(true, true, []leanCommentBlockProfile{wide, p}, nil)
	run(true, true, []leanCommentBlockProfile{p, {tag: -4}}, nil)
	run(false, true, []leanCommentBlockProfile{{tag: 0, data: "<nil>"}, p}, []*LinkDef{u1, nil, n2})
	run(true, true, []leanCommentBlockProfile{{tag: 2, text: []leanCommentNode{{kind: 6}}}}, []*LinkDef{u1})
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
				k := 1 + rng.IntN(6)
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
			profiles := make([]leanCommentBlockProfile, rng.IntN(5))
			for i := range profiles {
				b := &profiles[i]
				b.tag = 1 + rng.IntN(4)
				if rng.IntN(8) == 0 {
					b.tag = rng.IntN(5) - 4
				}
				b.force = rng.IntN(2) == 0
				b.before = rng.IntN(2) == 0
				if b.tag == 0 {
					b.data = "<nil>"
				}
				if b.tag == 3 {
					b.data = raw()
				}
				if b.tag == 1 || b.tag == 2 {
					b.text = generate(2)
				}
				if b.tag == 4 {
					b.items = make([]*leanBlockItem, rng.IntN(4))
					for i := range b.items {
						if rng.IntN(9) == 0 {
							continue
						}
						item := &leanBlockItem{paragraphs: make([]leanBlockParagraph, rng.IntN(3))}
						if rng.IntN(2) == 0 {
							item.number = raw()
						}
						for j := range item.paragraphs {
							item.paragraphs[j] = leanBlockParagraph{1, generate(1)}
						}
						b.items[i] = item
					}
				}
			}
			definitions := make([]*LinkDef, rng.IntN(8))
			for i := range definitions {
				if rng.IntN(13) != 0 {
					definitions[i] = &LinkDef{Text: raw(), URL: raw(), Used: rng.IntN(2) == 0}
				}
			}
			run(rng.IntN(2) == 0, rng.IntN(16) != 0, profiles, definitions)
		}
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
}
