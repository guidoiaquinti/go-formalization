package comment

import (
	"bytes"
	"testing"
)

func TestGoLeanHTMLPrinterBlockReview(t *testing.T) {
	paragraph := func(s string) *Paragraph { return &Paragraph{Text: []Text{Plain(s)}} }
	p := &htmlPrinter{Printer: &Printer{}}
	var out bytes.Buffer
	out.WriteString("prefix\n")
	p.block(&out, &List{Items: []*ListItem{
		{Number: "2", Content: []Block{paragraph("first")}},
		{Number: "3", Content: []Block{paragraph("second")}},
		{Number: "5", Content: []Block{paragraph("third")}},
	}})
	p.block(&out, paragraph("outside"))
	want := "prefix\n<ol>\n<li value=\"2\">first\n<li>second\n<li value=\"5\">third\n</ol>\n<p>outside\n"
	if out.String() != want || p.tight {
		t.Fatalf("ordered list output %q, tight=%t, want %q", out.String(), p.tight, want)
	}
	out.Reset()
	p.block(&out, &List{ForceBlankBetween: true, Items: []*ListItem{{Content: []Block{paragraph("loose")}}}})
	if want := "<ul>\n<li><p>loose\n</ul>\n"; out.String() != want {
		t.Fatalf("loose list output %q, want %q", out.String(), want)
	}
}
