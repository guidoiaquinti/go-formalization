package main

import (
	"fmt"
	"go/doc/comment"
	"log"
	"math/rand/v2"
	"strconv"
	"strings"
	"unicode"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func encodeText(out *strings.Builder, items []comment.Text) {
	for _, item := range items {
		switch item := item.(type) {
		case comment.Plain:
			encodeString(out, 1, string(item))
		case comment.Italic:
			encodeString(out, 2, string(item))
		case *comment.Link:
			fmt.Fprint(out, "3 ")
			encodeText(out, item.Text)
		case *comment.DocLink:
			fmt.Fprint(out, "4 ")
			encodeText(out, item.Text)
		case nil:
			fmt.Fprint(out, "5 ")
		default:
			panic("unsupported heading text")
		}
	}
	fmt.Fprint(out, "0 ")
}

func encodeString(out *strings.Builder, tag int, text string) {
	fmt.Fprintf(out, "%d %d ", tag, len(text))
	for i := range len(text) {
		fmt.Fprintf(out, "%d ", text[i])
	}
}

func reference(items []comment.Text) string {
	stack := [][]comment.Text{items}
	var text strings.Builder
	for len(stack) != 0 {
		last := len(stack) - 1
		tail := stack[last]
		if len(tail) == 0 {
			stack = stack[:last]
			continue
		}
		stack[last] = tail[1:]
		switch node := tail[0].(type) {
		case comment.Plain:
			text.WriteString(string(node))
		case comment.Italic:
			text.WriteString(string(node))
		case *comment.Link:
			stack = append(stack, node.Text)
		case *comment.DocLink:
			stack = append(stack, node.Text)
		}
	}
	trimmed := strings.TrimFunc(text.String(), unicode.IsSpace)
	if trimmed == "" {
		return ""
	}
	return "hdr-" + strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' || r >= 'A' && r <= 'Z' || r == '_' || r >= 'a' && r <= 'z' {
			return r
		}
		return '_'
	}, trimmed)
}

func randomText(rng *rand.Rand, depth int) []comment.Text {
	nodes := make([]comment.Text, rng.IntN(5))
	for i := range nodes {
		kind := rng.IntN(5)
		if depth > 0 {
			switch kind {
			case 3:
				nodes[i] = &comment.Link{Text: randomText(rng, depth-1), URL: "example.com"}
				continue
			case 4:
				nodes[i] = &comment.DocLink{Text: randomText(rng, depth-1), Name: "Ignored"}
				continue
			}
		}
		if kind == 2 {
			continue
		}
		var payload strings.Builder
		for range rng.IntN(11) {
			switch rng.IntN(3) {
			case 0:
				payload.WriteByte(byte(rng.Uint32()))
			case 1:
				payload.WriteRune(rune(rng.IntN(unicode.MaxRune + 1)))
			case 2:
				const common = " Go_Doc-09\t\r\n"
				payload.WriteByte(common[rng.IntN(len(common))])
			}
		}
		if kind == 1 {
			nodes[i] = comment.Italic(payload.String())
		} else {
			nodes[i] = comment.Plain(payload.String())
		}
	}
	return nodes
}

func reply(s string) string {
	var out strings.Builder
	out.WriteByte('0')
	for i := range len(s) {
		out.WriteByte(',')
		out.WriteString(strconv.Itoa(int(s[i])))
	}
	return out.String()
}

func main() {
	var input strings.Builder
	var expected []string
	add := func(items []comment.Text) {
		want := reference(items)
		heading := comment.Heading{Text: items}
		if got := heading.DefaultID(); got != want {
			log.Fatalf("case %d: heading %#v: Go returned %q, want %q", len(expected), items, got, want)
		}
		encodeText(&input, items)
		input.WriteByte('\n')
		expected = append(expected, reply(want))
	}
	fixed := [][]comment.Text{
		nil,
		{nil, comment.Italic(""), &comment.Link{URL: "ignored"}},
		{comment.Plain("Go Doc Comments")},
		{comment.Plain("  \t\r\n")},
		{comment.Plain(" \u3000\u00a0 Go\nDoc\u3000 ")},
		{comment.Italic("Ä中🚀 _-0Zz")},
		{comment.Plain("\xf0\x9f"), comment.Italic("\x9a\x80")},
		{comment.Plain("\xe3"), &comment.Link{Text: []comment.Text{comment.Italic("\x80\x80"), comment.Plain("Hi")}}},
		{comment.Plain("\xff\xed\xa0\x80\x80")},
		{comment.Plain("\xc2"), &comment.DocLink{Text: []comment.Text{comment.Italic("\xa0x"), nil, &comment.Link{Text: []comment.Text{comment.Plain("y")}}}}},
		{comment.Plain("x\u200dy\u200bz")},
	}
	for _, items := range fixed {
		add(items)
	}
	for value := range 256 {
		add([]comment.Text{comment.Plain(string([]byte{byte(value)}))})
	}
	for _, r := range []rune{
		'\t', '\n', '\v', '\f', '\r', ' ', '\u0085', '\u00a0', '\u1680',
		'\u2000', '\u2001', '\u2002', '\u2003', '\u2004', '\u2005', '\u2006', '\u2007', '\u2008', '\u2009', '\u200a',
		'\u2028', '\u2029', '\u202f', '\u205f', '\u3000',
	} {
		add([]comment.Text{comment.Plain(string(r))})
		add([]comment.Text{comment.Plain(string(r) + "A" + string(r) + "b" + string(r))})
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			add(randomText(rng, 3))
		}
	}
	for i, got := range check.LeanRows("godiff-doc-comment-heading-default-id", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("case %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("Go and Lean agreed on %d heading identifiers (PCG seeds 17, 103, 2027, stream 0)\n", len(expected))
}
