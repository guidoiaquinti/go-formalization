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

func markdownFixturePrinter(mode int) *mdPrinter {
	if mode == 0 {
		return nil
	}
	if mode == 5 {
		return new(mdPrinter)
	}
	p := &mdPrinter{Printer: new(Printer)}
	switch mode {
	case 2:
		p.DocLinkURL = func(*DocLink) string { return "" }
	case 3:
		p.DocLinkURL = func(d *DocLink) string { return "(" + d.Name + ")" }
	case 4:
		p.DocLinkURL = func(*DocLink) string { panic("fixture callback") }
	}
	return p
}

func markdownFixtureLine(raw []byte) string {
	line := string(bytes.TrimSpace(raw))
	if len(line) == 0 {
		return ""
	}
	if strings.ContainsRune("+-*#", rune(line[0])) {
		return "\\" + line
	}
	digits := len(line) - len(strings.TrimLeft(line, "0123456789"))
	if digits > 0 && digits < len(line) && (line[digits] == '.' || line[digits] == ')') {
		return line[:digits] + "\\" + line[digits:]
	}
	return line
}

func TestGoLeanDocCommentMDPrinterText(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_DOC_COMMENT_MD_PRINTER_TEXT_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	field := func(value []byte) {
		fmt.Fprintf(w, " %d", len(value))
		for _, b := range value {
			fmt.Fprintf(w, " %d", b)
		}
	}
	var encode func([]inlineNode)
	encode = func(nodes []inlineNode) {
		for _, n := range nodes {
			fmt.Fprintf(w, " %d", n.Kind)
			if n.Kind != 5 {
				field(n.Value)
			}
			if n.Kind == 3 || n.Kind == 4 {
				encode(n.Body)
			}
		}
		fmt.Fprint(w, " 0")
	}
	run := func(mode, outMode int, unread bool, initial []byte, nodes []inlineNode) {
		bit := 0
		if unread {
			bit = 1
		}
		fmt.Fprintf(w, "%d %d %d", mode, outMode, bit)
		field(initial)
		encode(nodes)
		text := buildInline(nodes)
		p := markdownFixturePrinter(mode)
		var out *bytes.Buffer
		switch outMode {
		case 1:
			out = new(bytes.Buffer)
			if unread {
				out.WriteByte('!')
			}
			out.Write(initial)
			if unread {
				if _, err := out.ReadByte(); err != nil {
					t.Fatal(err)
				}
			}
		case 2:
			if p != nil {
				out = &p.raw
			}
		}
		wantFailed := p == nil
		wantOut := ""
		if out != nil {
			wantOut = out.String()
		}
		wantUnread := outMode == 1 && unread
		wantScratch := ""
		if p != nil {
			p.raw.WriteString("discarded prior scratch")
			if _, err := p.raw.ReadByte(); err != nil {
				t.Fatal(err)
			}
			ref := markdownFixturePrinter(mode)
			wantFailed = catch(func() { ref.rawText(&ref.raw, text) })
			wantScratch = ref.raw.String()
			if outMode == 2 {
				wantOut = wantScratch
			}
			if !wantFailed {
				line := markdownFixtureLine(ref.raw.Bytes())
				if line != "" {
					if out == nil {
						wantFailed = true
					} else {
						wantOut += line
						wantUnread = false
					}
					if outMode == 2 {
						wantScratch = wantOut
					}
				}
			}
		}
		panicObserved := catch(func() { p.text(out, text) })
		if panicObserved != wantFailed || out != nil && out.String() != wantOut || p != nil && p.raw.String() != wantScratch {
			t.Fatalf("mode=%d output=%d panic=%v/%v, wanted output %q, scratch %q",
				mode, outMode, panicObserved, wantFailed, wantOut, wantScratch)
		}
		dump := func(buffer *bytes.Buffer, wasUnread bool) string {
			if buffer == nil {
				return "nil"
			}
			raw := buffer.String()
			gotUnread := buffer.UnreadByte() == nil
			if gotUnread != wasUnread {
				t.Fatal("buffer unread eligibility differs")
			}
			var result strings.Builder
			if gotUnread {
				result.WriteString("1:")
			} else {
				result.WriteString("0:")
			}
			for i := range len(raw) {
				if i > 0 {
					result.WriteByte(',')
				}
				fmt.Fprint(&result, raw[i])
			}
			return result.String()
		}
		state := "ok"
		if panicObserved {
			state = "panic"
		}
		scratchWire := "nil"
		if p != nil {
			scratchWire = dump(&p.raw, false)
		}
		outWire := scratchWire
		if outMode != 2 {
			outWire = dump(out, wantUnread)
		}
		fmt.Fprintf(w, "~%s|%s|%s\n", state, scratchWire, outWire)
	}
	plain := func(value string) []inlineNode { return []inlineNode{{Kind: 1, Value: []byte(value)}} }
	run(0, 1, true, []byte("old"), plain("ignored"))
	run(1, 0, false, nil, plain(" \t\n\u2002"))
	run(1, 1, true, []byte("old"), plain(" \t\n"))
	run(1, 0, false, nil, plain(" # item"))
	run(1, 1, true, nil, plain("   #heading  "))
	run(1, 1, false, nil, plain("1. item"))
	run(1, 1, false, nil, plain("0123456789) x"))
	run(1, 2, false, nil, plain(" 12. next\n"))
	run(1, 2, false, nil, []inlineNode{{Kind: 2, Value: []byte("italic")}})
	run(1, 1, false, nil, plain("123yes)"))
	run(1, 1, false, nil, plain("123"))
	run(4, 1, true, []byte("first"), []inlineNode{{Kind: 1, Value: []byte("prefix")}, {Kind: 4}})
	for _, seed := range []uint64{17, 2718, 65537} {
		rng := rand.New(rand.NewPCG(seed, 0))
		fragments := []string{"", " ", "\n", "\t", "\u2002", "\u3000", "+", "-", "*", "#",
			"1.", "123)", "12a", "123", "001)", "!=", "\x00", "\xff", "[label]", "words"}
		raw := func() []byte {
			var result strings.Builder
			for range rng.IntN(5) {
				if rng.IntN(4) == 0 {
					result.WriteByte(byte(rng.Uint32()))
				} else {
					result.WriteString(fragments[rng.IntN(len(fragments))])
				}
			}
			return []byte(result.String())
		}
		var generate func(int) []inlineNode
		generate = func(depth int) []inlineNode {
			nodes := make([]inlineNode, rng.IntN(5))
			for i := range nodes {
				k := 1 + rng.IntN(5)
				if depth == 0 && (k == 3 || k == 4) {
					k = 1
				}
				nodes[i].Kind = k
				nodes[i].Value = raw()
				if k == 3 || k == 4 {
					nodes[i].Body = generate(depth - 1)
				}
			}
			return nodes
		}
		for range 20000 {
			run(rng.IntN(6), rng.IntN(3), rng.IntN(2) == 0, raw(), generate(2))
		}
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
}
