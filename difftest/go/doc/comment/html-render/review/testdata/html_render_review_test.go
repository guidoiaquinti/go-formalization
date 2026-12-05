package comment

import (
	"bytes"
	"testing"
)

func TestGoLeanHTMLRenderReview(t *testing.T) {
	resolve := func(link *DocLink) string {
		if link.Name == "Guide" {
			return "/guide?topic=types&page=2"
		}
		return ""
	}
	p := &Printer{DocLinkURL: resolve}
	t.Run("inline", func(t *testing.T) {
		ordinary := &Link{Text: []Text{Italic("Types & values")}}
		unresolved := &DocLink{Name: "Unresolved", Text: []Text{Plain("local")}}
		resolved := &DocLink{Name: "Guide", Text: []Text{Plain("Go guide")}}
		text := []Text{nil, Plain("See "), ordinary, Plain(" or "), unresolved, Plain(" and "), resolved}
		const prefix = "Start: "
		const want = prefix + `See <a href=""><i>Types &amp; values</i></a> or local and <a href="/guide?topic=types&amp;page=2">Go guide</a>`
		check := func(render func(*htmlPrinter, *bytes.Buffer, []Text)) bool {
			hp := &htmlPrinter{Printer: p, tight: true}
			out := bytes.NewBufferString(prefix)
			render(hp, out, text)
			return out.String() == want && hp.tight
		}
		if !check((*htmlPrinter).text) {
			t.Fatal("inline rendering changed the prefix, wrappers, escaped bytes or tight flag")
		}
		dropEmptyOrdinaryAnchor := func(hp *htmlPrinter, out *bytes.Buffer, input []Text) {
			for _, node := range input {
				if link, ok := node.(*Link); ok && link.URL == "" {
					hp.text(out, link.Text)
				} else {
					hp.text(out, []Text{node})
				}
			}
		}
		wrapUnresolved := func(hp *htmlPrinter, out *bytes.Buffer, input []Text) {
			for _, node := range input {
				if link, ok := node.(*DocLink); ok && resolve(link) == "" {
					node = &Link{Text: link.Text}
				}
				hp.text(out, []Text{node})
			}
		}
		if check(dropEmptyOrdinaryAnchor) || check(wrapUnresolved) {
			t.Fatal("inline witness accepted a mutant that changed empty-URL wrapping")
		}
	})
	t.Run("document", func(t *testing.T) {
		paragraph := func(body string) *Paragraph { return &Paragraph{Text: []Text{Plain(body)}} }
		list := &List{Items: []*ListItem{{Content: []Block{paragraph("item")}}}}
		doc := &Doc{Content: []Block{list, paragraph("A & B"), &Code{Text: "sample\n"}}}
		const want = "<ul>\n<li>item\n</ul>\n<p>A &amp; B\n<pre>sample\n</pre>\n"
		for range 2 {
			if got := p.HTML(doc); string(got) != want {
				t.Fatalf("HTML bytes = %q, want %q", got, want)
			}
		}
		if p.HTML(&Doc{Content: []Block{}}) != nil {
			t.Fatal("an empty document must return a nil slice")
		}
		wrongStart := &htmlPrinter{Printer: p, tight: true}
		var tight bytes.Buffer
		// Put the paragraph first so it observes the initial tight setting.
		first := &Doc{Content: []Block{paragraph("First"), list}}
		const firstWant = "<p>First\n<ul>\n<li>item\n</ul>\n"
		if got := p.HTML(first); string(got) != firstWant {
			t.Fatalf("HTML initial loose state = %q, want %q", got, firstWant)
		}
		for _, block := range first.Content {
			wrongStart.block(&tight, block)
		}
		if tight.String() == firstWant {
			t.Fatal("document witness accepted an initially tight printer")
		}
	})
}
