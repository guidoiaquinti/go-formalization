package comment

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
)

type inlineNode struct {
	Kind  int
	Value []byte
	Body  []inlineNode
}

type inlineFixture struct {
	Markdown, Buffer, Unread bool
	Printer                  int
	Initial                  []byte
	Text                     []inlineNode
}

func buildInline(nodes []inlineNode) []Text {
	out := make([]Text, len(nodes))
	for i, n := range nodes {
		switch n.Kind {
		case 1:
			out[i] = Plain(n.Value)
		case 2:
			out[i] = Italic(n.Value)
		case 3:
			out[i] = &Link{URL: string(n.Value), Text: buildInline(n.Body)}
		case 4:
			out[i] = &DocLink{Name: string(n.Value), Text: buildInline(n.Body)}
		}
	}
	return out
}

func catch(call func()) (panicked bool) {
	defer func() { panicked = recover() != nil }()
	call()
	return false
}

func observeInline(t *testing.T, f inlineFixture) string {
	t.Helper()
	var row strings.Builder
	text := buildInline(f.Text)
	var output string
	if !f.Markdown {
		var p *textPrinter
		if f.Printer != 0 {
			p = new(textPrinter)
		}
		var out *strings.Builder
		if f.Buffer {
			out = new(strings.Builder)
			out.Write(f.Initial)
		}
		if catch(func() { p.oneLongLine(out, text) }) {
			return "panic"
		}
		if out == nil {
			return "nil"
		}
		row.WriteString("ok")
		output = out.String()
	} else {
		var p *mdPrinter
		if f.Printer != 0 {
			p = &mdPrinter{Printer: new(Printer)}
			switch f.Printer {
			case 2:
				p.DocLinkURL = func(*DocLink) string { return "" }
			case 3:
				p.DocLinkURL = func(d *DocLink) string { return "(" + d.Name + ")" }
			case 4:
				p.DocLinkURL = func(*DocLink) string { panic("callback") }
			}
		}
		var out *bytes.Buffer
		if f.Buffer {
			out = new(bytes.Buffer)
			if f.Unread {
				out.WriteByte('!')
			}
			out.Write(f.Initial)
			if f.Unread {
				if _, err := out.ReadByte(); err != nil {
					t.Fatal(err)
				}
			}
		}
		tag := "ok"
		if catch(func() { p.rawText(out, text) }) {
			tag = "panic"
		}
		if out == nil {
			return tag + " nil"
		}
		output = out.String()
		unread := 0
		if out.UnreadByte() == nil {
			unread = 1
		}
		fmt.Fprintf(&row, "%s %d", tag, unread)
	}
	for i := range len(output) {
		fmt.Fprintf(&row, " %d", output[i])
	}
	return row.String()
}

func TestGoLeanInlineRender(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_DOC_INLINE_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Input inlineFixture
		Want  string
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for i, c := range cases {
		if got := observeInline(t, c.Input); got != c.Want {
			t.Fatalf("case %d %+v: Go = %q, want %q", i, c.Input, got, c.Want)
		}
	}
}
