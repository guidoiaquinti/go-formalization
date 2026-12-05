package comment

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

func parseReviewInline(d *parseDoc, block Block) {
	switch b := block.(type) {
	case *Paragraph:
		b.Text = d.parseLinkedText(string(b.Text[0].(Plain)))
	case *List:
		for _, item := range b.Items {
			for _, child := range item.Content {
				parseReviewInline(d, child)
			}
		}
	}
}

// Deliberately interpret inline text during the first pass, before a
// later definition can make an earlier use into a link.
func parseReviewImmediate(p *Parser, text string) *Doc {
	lines := unindent(strings.Split(text, "\n"))
	d := &parseDoc{
		Parser: p, Doc: new(Doc), links: make(map[string]*LinkDef), lines: lines,
		lookupSym: func(string, string) bool { return false },
	}
	var previous span
	for _, s := range parseSpans(lines) {
		var block Block
		switch s.kind {
		case spanPara:
			block = d.paragraph(lines[s.start:s.end])
		case spanList:
			block = d.list(lines[s.start:s.end], previous.end < s.start)
		case spanHeading:
			block = d.heading(lines[s.start])
		case spanOldHeading:
			block = d.oldHeading(lines[s.start])
		case spanCode:
			block = d.code(lines[s.start:s.end])
		}
		if block != nil {
			parseReviewInline(d, block)
			d.Content = append(d.Content, block)
		}
		previous = s
	}
	return d.Doc
}

func TestGoLeanParserParseReview(t *testing.T) {
	const primary = "https://first.example"
	const alternate = "https://second.example"
	ref := func() Text { return &Link{Text: []Text{Plain("Ref")}, URL: primary} }
	paragraph := func(text ...Text) *Paragraph { return &Paragraph{Text: text} }
	cases := []struct {
		input string
		want  *Doc
	}{
		{
			"See [Ref].\n\n[Ref]: " + primary + "\n[Ref]: " + alternate,
			&Doc{
				Content: []Block{paragraph(Plain("See "), ref(), Plain("."))},
				Links: []*LinkDef{
					{Text: "Ref", URL: primary, Used: true},
					{Text: "Ref", URL: alternate},
				},
			},
		},
		{
			"Intro.\n\n  - [Ref]\n  - other\n\n[Ref]: " + primary,
			&Doc{
				Content: []Block{paragraph(Plain("Intro.")), &List{
					ForceBlankBefore: true,
					Items: []*ListItem{
						{Content: []Block{paragraph(ref())}},
						{Content: []Block{paragraph(Plain("other"))}},
					},
				}},
				Links: []*LinkDef{{Text: "Ref", URL: primary, Used: true}},
			},
		},
		{
			"# Heading [Ref]\n\nWords.\n\n    code [Ref]\n\n[Ref]: " + primary,
			&Doc{
				Content: []Block{
					&Heading{Text: []Text{Plain("Heading [Ref]")}},
					paragraph(Plain("Words.")),
					&Code{Text: "code [Ref]\n"},
				},
				Links: []*LinkDef{{Text: "Ref", URL: primary}},
			},
		},
	}
	var p Parser
	immediate, reverse, clearUsed := 0, 0, 0
	for i, c := range cases {
		got := p.Parse(c.input)
		if !reflect.DeepEqual(got, c.want) {
			t.Fatalf("fixture %d: document \n%#v\n does not match expected \n%#v", i, got, c.want)
		}
		if !reflect.DeepEqual(parseReviewImmediate(&p, c.input), c.want) {
			immediate++
		}
		reordered := p.Parse(c.input)
		slices.Reverse(reordered.Links)
		if !reflect.DeepEqual(reordered, c.want) {
			reverse++
		}
		cleared := p.Parse(c.input)
		for _, link := range cleared.Links {
			link.Used = false
		}
		if !reflect.DeepEqual(cleared, c.want) {
			clearUsed++
		}
	}
	if immediate != 2 || reverse != 1 || clearUsed != 2 {
		t.Fatalf("immediate, reverse and clear-used mutants differed %d, %d, %d times", immediate, reverse, clearUsed)
	}
	nilPanics := func() (panicked bool) {
		defer func() { panicked = recover() != nil }()
		(*Parser)(nil).Parse("")
		return false
	}()
	if !nilPanics {
		t.Fatal("nil Parser receiver did not panic")
	}
	t.Logf("three document fixtures and nil receiver passed; immediate, reverse and clear-used mutants differed %d, %d, %d times", immediate, reverse, clearUsed)
}
