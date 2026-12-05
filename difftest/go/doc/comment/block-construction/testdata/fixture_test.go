package comment

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

type constructorFixture struct {
	Receiver, Heading bool
	Line              []byte
	Lines             [][]byte
}

func result(tag, text string) string {
	var row strings.Builder
	row.WriteString(tag)
	for i := range len(text) {
		fmt.Fprintf(&row, " %d", text[i])
	}
	return row.String()
}

func headingResult(d *parseDoc, line string) (out Block, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return d.heading(line), false
}

func observe(t *testing.T, f constructorFixture) string {
	t.Helper()
	var d *parseDoc
	var parser Parser
	def := &LinkDef{Text: "label", URL: "example"}
	paragraph := &Paragraph{Text: []Text{Plain("sentinel")}}
	doc := Doc{Content: []Block{paragraph}, Links: []*LinkDef{def}}
	if f.Receiver {
		d = &parseDoc{
			Parser: &parser, Doc: &doc,
			links: map[string]*LinkDef{"label": def}, lines: []string{"unchanged"},
			lookupSym: func(string, string) bool { t.Fatal("unexpected symbol lookup"); return false },
		}
		parser.LookupPackage = func(string) (string, bool) { t.Fatal("unexpected package lookup"); return "", false }
		defer func() {
			if d.Parser != &parser || d.Doc != &doc || !slices.Equal(d.lines, []string{"unchanged"}) ||
				len(d.links) != 1 || d.links["label"] != def || !slices.Equal(doc.Content, []Block{paragraph}) ||
				!slices.Equal(doc.Links, []*LinkDef{def}) || *def != (LinkDef{Text: "label", URL: "example"}) ||
				len(paragraph.Text) != 1 || paragraph.Text[0] != Plain("sentinel") ||
				d.lookupSym == nil || parser.LookupPackage == nil {
				t.Fatal("constructor modified parser fields")
			}
		}()
	}
	if f.Heading {
		out, panicked := headingResult(d, string(f.Line))
		if panicked {
			return "panic"
		}
		h, ok := out.(*Heading)
		if !ok || h == nil || len(h.Text) != 1 {
			t.Fatalf("unexpected heading: %#v", out)
		}
		text, ok := h.Text[0].(Plain)
		if !ok {
			t.Fatalf("unexpected heading text: %#v", h.Text[0])
		}
		again, panicked := headingResult(d, string(f.Line))
		if panicked || again == out {
			t.Fatal("expected a fresh heading")
		}
		return result("heading plain", string(text))
	}
	var lines []string
	if f.Lines != nil {
		lines = make([]string, len(f.Lines), len(f.Lines)+3)
		for i, b := range f.Lines {
			lines[i] = string(b)
		}
	}
	storage := lines[:cap(lines)]
	original := slices.Clone(storage)
	code := d.code(lines)
	if code == nil || code == d.code(lines) {
		t.Fatal("expected fresh code")
	}
	if !slices.Equal(storage, original) {
		t.Fatal("code constructor modified input slice")
	}
	return result("code", code.Text)
}

func TestGoLeanBlockConstruction(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_DOC_BLOCK_CONSTRUCTION_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Input constructorFixture
		Want  string
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for i, c := range cases {
		if got := observe(t, c.Input); got != c.Want {
			t.Fatalf("case %d %+v: Go = %q, want %q", i, c.Input, got, c.Want)
		}
	}
}
