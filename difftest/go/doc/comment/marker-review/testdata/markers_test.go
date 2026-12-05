package comment

import "testing"

func TestGoLeanMarkerReview(t *testing.T) {
	// Typed nil values still dispatch to each pointer receiver's marker.
	for _, block := range []Block{(*Code)(nil), (*Heading)(nil), (*List)(nil), (*Paragraph)(nil)} {
		block.block()
	}
	for _, text := range []Text{Plain("plain"), Italic("italic"), (*Link)(nil), (*DocLink)(nil)} {
		text.text()
	}

	code := &Code{Text: "fixture\n"}
	heading := &Heading{Text: []Text{Plain("heading")}}
	list := &List{ForceBlankBefore: true, Items: []*ListItem{{Number: "1"}}}
	paragraph := &Paragraph{Text: []Text{Plain("paragraph")}}
	link := &Link{Auto: true, URL: "example.org", Text: []Text{Plain("link")}}
	docLink := &DocLink{Name: "Symbol", Text: []Text{Plain("doc")}}
	for _, block := range []Block{code, heading, list, paragraph} {
		block.block()
	}
	for _, text := range []Text{link, docLink} {
		text.text()
	}
	if code.Text != "fixture\n" || len(heading.Text) != 1 || heading.Text[0] != Plain("heading") ||
		!list.ForceBlankBefore || len(list.Items) != 1 || list.Items[0] == nil || list.Items[0].Number != "1" ||
		len(paragraph.Text) != 1 || paragraph.Text[0] != Plain("paragraph") ||
		!link.Auto || link.URL != "example.org" || len(link.Text) != 1 || link.Text[0] != Plain("link") ||
		docLink.Name != "Symbol" || len(docLink.Text) != 1 || docLink.Text[0] != Plain("doc") {
		t.Fatal("a marker changed its populated receiver")
	}
}
