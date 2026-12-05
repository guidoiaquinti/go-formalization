package comment

import (
	"bytes"
	"strings"
	"testing"
)

func TestGoLeanImportAndTextReview(t *testing.T) {
	t.Run("import names", func(t *testing.T) {
		for _, c := range []byte{'A', 'z', '0', '-', '.', '~', '_', '+'} {
			if !importPathOK(c) {
				t.Errorf("importPathOK(%q) = false", c)
			}
		}
		for _, c := range []byte{'/', ' ', ':', 0x80} {
			if importPathOK(c) {
				t.Errorf("importPathOK(%q) = true", c)
			}
		}
		if !validImportPathElem("pkg.v2+old") || validImportPathElem(".pkg") ||
			validImportPathElem("pkg.") || validImportPathElem("") {
			t.Error("validImportPathElem did not distinguish interior dots from edge dots")
		}
		for _, test := range []struct {
			path string
			want bool
		}{
			{"example.org/pkg-v2", true}, {"example.org/-helper", true}, {"-helper/pkg", false},
			{"example.org//pkg", false}, {"example.org/pkg/", false}, {"example.org/café", false},
		} {
			if got := validImportPath(test.path); got != test.want {
				t.Errorf("validImportPath(%q) = %t, want %t", test.path, got, test.want)
			}
		}
	})

	t.Run("link definitions", func(t *testing.T) {
		def, ok := parseLink("[Guide]:\t https://example.org/guide \u00a0")
		if !ok || def == nil || def.Text != "Guide" || def.URL != "https://example.org/guide" || def.Used {
			t.Fatalf("parseLink = (%+v, %t)", def, ok)
		}
		if _, ok := parseLink("[Guide]:https://example.org/guide"); ok {
			t.Fatal("link definition without a separator was accepted")
		}
		const first = "[Guide]: https://example.org/first"
		const second = "[Guide]: https://example.org/second"
		d := &parseDoc{Doc: new(Doc), links: make(map[string]*LinkDef)}
		if block := d.paragraph([]string{first, "ordinary text"}); block == nil ||
			len(d.Links) != 0 || len(d.links) != 0 {
			t.Fatal("a paragraph containing prose committed some link definitions")
		}
		if block := d.paragraph([]string{first, second}); block != nil ||
			len(d.Links) != 2 || d.links["Guide"] != d.Links[0] ||
			d.Links[1].URL != "https://example.org/second" {
			t.Fatal("duplicate definitions did not preserve order and first-definition lookup")
		}
	})

	t.Run("text rendering", func(t *testing.T) {
		nodes := []Text{Plain("A\n"), Italic("x_y"), &Link{Text: []Text{Plain(" guide")}, URL: "https://example.org/guide"},
			&DocLink{Text: []Text{Italic(" now")}, Name: "Ignored"}}
		var text *textPrinter
		var line strings.Builder
		line.WriteString("prefix:")
		text.oneLongLine(&line, nodes)
		if got := line.String(); got != "prefix:A\nx_y guide now" {
			t.Errorf("oneLongLine = %q", got)
		}
		calls := 0
		markdown := &mdPrinter{Printer: &Printer{DocLinkURL: func(link *DocLink) string {
			calls++
			if link != nodes[3] {
				t.Fatal("markdown lookup did not receive the original DocLink")
			}
			return ""
		}}}
		out := bytes.NewBufferString("prefix:")
		markdown.rawText(out, nodes)
		if got := out.String(); got != "prefix:A *x\\_y*[ guide](https://example.org/guide)* now*" || calls != 1 {
			t.Errorf("rawText = %q", got)
		}
	})
}
