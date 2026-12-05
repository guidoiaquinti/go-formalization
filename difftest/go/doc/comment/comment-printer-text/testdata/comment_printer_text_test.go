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

func TestGoLeanDocCommentCommentPrinterText(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_DOC_COMMENT_COMMENT_PRINTER_TEXT_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	field := func(s string) {
		fmt.Fprintf(w, " %d", len(s))
		for i := range len(s) {
			fmt.Fprintf(w, " %d", s[i])
		}
	}
	run := func(receiver, buffer, unread bool, pad, prefix string, nodes []leanCommentNode) {
		bit := func(b bool) int {
			if b {
				return 1
			}
			return 0
		}
		fmt.Fprintf(w, "%d %d %d", bit(receiver), bit(buffer), bit(unread))
		field(pad)
		field(prefix)
		text := leanCommentInput(w, nodes)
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
			p.text(out, pad, text)
			return
		}()
		suffix, wantFailed := leanCommentExpected(nodes, pad)
		if !buffer {
			wantFailed = wantFailed || suffix != ""
		}
		if failed != wantFailed {
			t.Fatalf("panic=%v, expected %v, nodes=%#v", failed, wantFailed, nodes)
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
			t.Fatalf("got %q unread=%v, expected %q unread=%v", actual, canUnread, prefix+suffix, unread && suffix == "")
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
	plain := func(s string) leanCommentNode { return leanCommentNode{kind: 1, raw: s} }
	italic := func(s string) leanCommentNode { return leanCommentNode{kind: 2, raw: s} }
	node := func(kind int, children ...leanCommentNode) leanCommentNode {
		return leanCommentNode{kind: kind, children: children}
	}
	run(false, false, false, "", "", nil)
	run(false, true, true, "++", "", []leanCommentNode{plain("")})
	run(false, true, true, "++", "old", []leanCommentNode{italic("\n\n"), plain("tail\n")})
	run(true, true, false, "\x00", "old", []leanCommentNode{node(3, plain("a\n")), node(4, italic("b")), node(5, plain("c"))})
	run(false, true, false, "", "", []leanCommentNode{node(5, node(3, node(4))), node(8)})
	run(true, true, true, "", "x", []leanCommentNode{node(6), plain("after")})
	run(false, true, true, "", "x", []leanCommentNode{node(7), plain("after")})
	run(true, true, false, "", "", []leanCommentNode{node(4, plain("before"), node(7)), plain("after")})
	run(true, false, true, "", "", []leanCommentNode{node(3, plain(""))})
	run(true, false, false, "", "", []leanCommentNode{node(4)})
	run(false, false, false, "", "", []leanCommentNode{node(7)})
	run(true, true, true, "", "", []leanCommentNode{plain("\xff\x00"), italic("\xfe")})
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
				kind := 1 + rng.IntN(8)
				if depth == 0 && kind >= 3 && kind <= 5 {
					kind = 1
				}
				nodes[i].kind = kind
				if kind <= 2 {
					nodes[i].raw = raw()
				}
				if kind >= 3 && kind <= 5 {
					nodes[i].children = generate(depth - 1)
				}
			}
			return nodes
		}
		for range 20000 {
			run(rng.IntN(2) == 0, rng.IntN(4) != 0, rng.IntN(2) == 0, raw(), raw(), generate(3))
		}
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
}
