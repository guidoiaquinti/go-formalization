package comment

import (
	"bufio"
	"bytes"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

func htmlRenderBytes(text string) []int {
	out := make([]int, len(text))
	for i := range len(text) {
		out[i] = int(text[i])
	}
	return out
}

func htmlRenderField(dst, field []int) []int {
	return append(append(dst, len(field)), field...)
}

func htmlRenderText(dst []int, text []Text, docURL func(*DocLink) string) []int {
	for _, part := range text {
		var tag int
		var field []int
		switch part := part.(type) {
		case Plain:
			tag, field = 1, htmlRenderBytes(string(part))
		case Italic:
			tag, field = 2, htmlRenderBytes(string(part))
		case *Link:
			tag = 3
			field = htmlRenderField(nil, htmlRenderBytes(part.URL))
			field = htmlRenderText(field, part.Text, docURL)
		case *DocLink:
			tag = 4
			field = htmlRenderField(nil, htmlRenderBytes(docURL(part)))
			field = htmlRenderText(field, part.Text, docURL)
		}
		dst = htmlRenderField(append(dst, tag), field)
	}
	return dst
}

func htmlRenderBlockText(dst []int, text []Text) []int {
	for _, part := range text {
		switch part := part.(type) {
		case Plain:
			dst = append(append(dst, -2, 0), htmlRenderBytes(string(part))...)
		case Italic:
			dst = append(append(dst, -2, 1), htmlRenderBytes(string(part))...)
		}
	}
	return dst
}

func TestGoLeanHTMLRender(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_DOC_HTML_RENDER_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	emit := func(row []int, got []byte, nilSlice bool) {
		for _, x := range row {
			fmt.Fprintf(out, " %d", x)
		}
		if nilSlice {
			fmt.Fprintln(out, "~nil")
			return
		}
		fields := make([]string, len(got))
		for i, b := range got {
			fields[i] = strconv.Itoa(int(b))
		}
		fmt.Fprintf(out, "~bytes:%s\n", strings.Join(fields, ","))
	}
	docURL := func(link *DocLink) string { return link.Name }
	escape := strings.NewReplacer("<", "&lt;", "&", "&amp;", ">", "&gt;", "'", "&apos;", "\"", "&quot;")
	var render func([]Text) string
	render = func(text []Text) string {
		var output strings.Builder
		for _, part := range text {
			switch part := part.(type) {
			case Plain:
				output.WriteString(escape.Replace(string(part)))
			case Italic:
				fmt.Fprintf(&output, "<i>%s</i>", escape.Replace(string(part)))
			case *Link:
				fmt.Fprintf(&output, `<a href="%s">%s</a>`, escape.Replace(part.URL), render(part.Text))
			case *DocLink:
				if url := docURL(part); url != "" {
					fmt.Fprintf(&output, `<a href="%s">%s</a>`, escape.Replace(url), render(part.Text))
				} else {
					output.WriteString(render(part.Text))
				}
			}
		}
		return output.String()
	}
	textCase := func(prefix string, text []Text) {
		printer := &htmlPrinter{Printer: &Printer{DocLinkURL: docURL}, tight: true}
		buffer := bytes.NewBufferString(prefix)
		printer.text(buffer, text)
		if want := prefix + render(text); buffer.String() != want || !printer.tight {
			t.Fatalf("text output %q, want %q; tight=%t", buffer.String(), want, printer.tight)
		}
		row := htmlRenderField([]int{0}, htmlRenderBytes(prefix))
		emit(htmlRenderText(row, text, docURL), buffer.Bytes(), false)
	}

	docCase := func(blocks []Block, level int, id string) {
		p := &Printer{HeadingLevel: level, HeadingID: func(*Heading) string { return id }}
		row := []int{1, level}
		for _, block := range blocks {
			row = append(row, -4)
			switch block := block.(type) {
			case nil:
				row = append(row, 0)
			case *Paragraph:
				row = htmlRenderBlockText(append(row, 1), block.Text)
			case *Heading:
				row = htmlRenderBlockText(htmlRenderField(append(row, 2), htmlRenderBytes(id)), block.Text)
			case *Code:
				row = append(append(row, 3), htmlRenderBytes(block.Text)...)
			case *List:
				force := 0
				if block.ForceBlankBetween {
					force = 1
				}
				row = append(row, 4, force)
				for _, item := range block.Items {
					row = append(append(row, -5), htmlRenderBytes(item.Number)...)
					for _, paragraph := range item.Content {
						row = htmlRenderBlockText(append(row, -3), paragraph.(*Paragraph).Text)
					}
				}
			default:
				t.Fatalf("unsupported test block %T", block)
			}
		}
		first := p.HTML(&Doc{Content: blocks})
		second := p.HTML(&Doc{Content: blocks})
		var separate bytes.Buffer
		for _, block := range blocks {
			(&htmlPrinter{Printer: p}).block(&separate, block)
		}
		if !bytes.Equal(first, second) || !bytes.Equal(first, separate.Bytes()) || (first == nil) != (len(blocks) == 0) {
			t.Fatalf("document render %q, repeat %q, isolated blocks %q", first, second, separate.Bytes())
		}
		emit(row, first, first == nil)
	}

	p := func(s string) *Paragraph { return &Paragraph{Text: []Text{Plain(s)}} }
	link := func(url string, body ...Text) *Link { return &Link{URL: url, Text: body} }
	doc := func(url string, body ...Text) *DocLink { return &DocLink{Name: url, Text: body} }
	textCase("", nil)
	textCase("prefix:", []Text{nil})
	textCase("", []Text{Plain("<>&'\"\x00\xff"), Italic("É")})
	textCase("", []Text{link("", Italic("empty URL"))})
	textCase("raw&", []Text{link("'&\"", Plain("title>"))})
	textCase("", []Text{doc("", Italic("no anchor"))})
	textCase("", []Text{doc("/x?y=1&z=2", Plain("doc"))})
	textCase(":", []Text{doc("", link("/a", Italic("inner")), Plain("tail")), Plain("end")})

	docCase(nil, 0, "")
	docCase([]Block{nil}, 0, "")
	docCase([]Block{p("<>&'\"\xff")}, 0, "")
	docCase([]Block{&Code{Text: "line\n"}, p("tail")}, 0, "")
	docCase([]Block{&Heading{Text: []Text{Italic("h")}}}, -1, "id<&")
	docCase([]Block{p("before"), &List{Items: []*ListItem{{Content: []Block{p("item")}}}}, p("after")}, 0, "")
	docCase([]Block{&List{ForceBlankBetween: true, Items: []*ListItem{{Number: "9", Content: []Block{p("one"), p("two")}}, {Number: "10"}}}}, 0, "")
	docCase([]Block{&Heading{}, &Code{}}, 5, "")

	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		raw := func() string {
			alphabet := []byte("AB x09<>&'\"\n\x00\xff")
			b := make([]byte, random.IntN(10))
			for i := range b {
				b[i] = alphabet[random.IntN(len(alphabet))]
			}
			return string(b)
		}
		var inline func(int) []Text
		inline = func(depth int) []Text {
			var items []Text
			for range random.IntN(4) {
				kinds := 3
				if depth > 0 {
					kinds = 5
				}
				switch random.IntN(kinds) {
				case 0:
					items = append(items, nil)
				case 1:
					items = append(items, Plain(raw()))
				case 2:
					items = append(items, Italic(raw()))
				case 3:
					items = append(items, link(raw(), inline(depth-1)...))
				case 4:
					items = append(items, doc(raw(), inline(depth-1)...))
				}
			}
			return items
		}
		for range 17_000 {
			textCase(raw(), inline(2))
			var blocks []Block
			for range random.IntN(6) {
				switch random.IntN(5) {
				case 0:
					blocks = append(blocks, nil)
				case 1:
					blocks = append(blocks, &Paragraph{Text: []Text{Plain(raw()), Italic(raw())}})
				case 2:
					blocks = append(blocks, &Heading{Text: []Text{Plain(raw())}})
				case 3:
					blocks = append(blocks, &Code{Text: raw()})
				case 4:
					number := ""
					if random.IntN(2) == 1 {
						number = strconv.Itoa(random.IntN(12) + 1)
					}
					blocks = append(blocks, &List{ForceBlankBetween: random.IntN(2) == 0,
						Items: []*ListItem{{Number: number, Content: []Block{p(raw())}}}})
				}
			}
			docCase(blocks, random.IntN(9)-2, raw())
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}
