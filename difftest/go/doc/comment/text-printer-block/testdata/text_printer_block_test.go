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
	"unicode/utf8"
)

type textBlockInline [3]string
type textBlockPart struct {
	kind int
	body textBlockInline
}
type textBlockItem struct {
	number  string
	content []textBlockPart
}
type textBlockFixture struct {
	present, buffer, force                    bool
	width, kind                               int
	prefix, codePrefix, scratch, output, code string
	body                                      textBlockInline
	items                                     []*textBlockItem
}

func makeTextBlockInline(x textBlockInline) []Text {
	return []Text{Plain(x[0]), Italic(x[1]), &Link{URL: "https://example.org", Text: []Text{
		&DocLink{ImportPath: "example.org/doc", Text: []Text{Plain(x[2])}},
	}}}
}

func makeTextBlock(f textBlockFixture) Block {
	switch f.kind {
	case -1:
		return (*Paragraph)(nil)
	case -2:
		return (*Heading)(nil)
	case -3:
		return (*Code)(nil)
	case -4:
		return (*List)(nil)
	case 1:
		return &Paragraph{Text: makeTextBlockInline(f.body)}
	case 2:
		return &Heading{Text: makeTextBlockInline(f.body)}
	case 3:
		return &Code{Text: f.code}
	case 4:
		list := &List{ForceBlankBetween: f.force}
		for _, raw := range f.items {
			var item *ListItem
			if raw != nil {
				item = &ListItem{Number: raw.number}
				for _, part := range raw.content {
					switch part.kind {
					case 1:
						item.Content = append(item.Content, &Paragraph{Text: makeTextBlockInline(part.body)})
					case -1:
						item.Content = append(item.Content, (*Paragraph)(nil))
					default:
						item.Content = append(item.Content, &Code{Text: "invalid paragraph"})
					}
				}
			}
			list.Items = append(list.Items, item)
		}
		return list
	default:
		return nil
	}
}

func textBlockWire(text string) string {
	parts := make([]string, len(text))
	for i := range len(text) {
		parts[i] = strconv.Itoa(int(text[i]))
	}
	return strings.Join(parts, ",")
}

func textBlockResult(got, scratch string, present, buffer, panicked bool) string {
	status := "ok"
	if panicked {
		status = "panic"
	}
	if present {
		scratch = textBlockWire(scratch)
	} else {
		scratch = "nil"
	}
	if buffer {
		got = textBlockWire(got)
	} else {
		got = "nil"
	}
	return status + ":" + scratch + ":" + got
}

func observeTextBlock(f textBlockFixture) (result string) {
	var printer *textPrinter
	var output *bytes.Buffer
	if f.present {
		printer = &textPrinter{prefix: f.prefix, codePrefix: f.codePrefix, width: f.width}
		printer.long.WriteString(f.scratch)
	}
	if f.buffer {
		output = bytes.NewBufferString("read!" + f.output)
		output.Next(len("read!"))
	}
	defer func() {
		panicked := recover() != nil
		text, scratch := "", ""
		if output != nil {
			text = output.String()
		}
		if printer != nil {
			scratch = printer.long.String()
		}
		result = textBlockResult(text, scratch, f.present, f.buffer, panicked)
	}()
	printer.block(output, makeTextBlock(f))
	return
}

// expectedTextBlock independently assembles the rendered bytes. It delegates
// only break positions to the already checked native wrap declaration.
func expectedTextBlock(f textBlockFixture) string {
	output, scratch := f.output, f.scratch
	finish := func(panic bool) string {
		return textBlockResult(output, scratch, f.present, f.buffer, panic)
	}
	write := func(s string) {
		output += s
	}
	nl := func() { output = strings.TrimRight(output, " \t") + "\n" }
	inline := func(body textBlockInline, indent string) {
		words := strings.Fields(scratch + strings.Join(body[:], ""))
		scratch = ""
		cuts := []int{0, len(words)}
		if f.width >= 0 && len(words) > 0 {
			cuts = wrap(words, f.width-utf8.RuneCountInString(indent))
		}
		for i := 1; i < len(cuts); i++ {
			if i > 1 {
				write(f.prefix + indent)
			}
			write(strings.Join(words[cuts[i-1]:cuts[i]], " "))
			nl()
		}
	}
	switch f.kind {
	case 0:
		if !f.buffer {
			return finish(true)
		}
		write("?<nil>\n")
	case -1, -2, 1, 2:
		if !f.present || !f.buffer {
			return finish(true)
		}
		write(f.prefix)
		if f.kind == 2 || f.kind == -2 {
			write("# ")
		}
		if f.kind < 0 {
			return finish(true)
		}
		inline(f.body, "")
	case -3, -4:
		return finish(true)
	case 3:
		if f.code == "" {
			return finish(false)
		}
		lines := strings.Split(f.code, "\n")
		if strings.HasSuffix(f.code, "\n") {
			lines = lines[:len(lines)-1]
		}
		for _, line := range lines {
			if !f.buffer || (!f.present && line != "") {
				return finish(true)
			}
			if line != "" {
				write(f.codePrefix + line)
			}
			nl()
		}
	case 4:
		loose := f.force
		if !loose {
			for _, item := range f.items {
				if item == nil {
					return finish(true)
				}
				if len(item.content) != 1 {
					loose = true
					break
				}
			}
		}
		for i, item := range f.items {
			if !f.present || !f.buffer {
				return finish(true)
			}
			if i > 0 && loose {
				write(f.prefix)
				nl()
			}
			write(f.prefix + " ")
			if item == nil {
				return finish(true)
			}
			if item.number == "" {
				write(" - ")
			} else {
				write(item.number + ". ")
			}
			for j, part := range item.content {
				if j > 0 {
					nl()
					write(f.prefix + "    ")
				}
				if part.kind != 1 {
					return finish(true)
				}
				inline(part.body, "    ")
			}
		}
	}
	return finish(false)
}

func TestGoLeanDocCommentTextPrinterBlock(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_DOC_COMMENT_TEXT_PRINTER_BLOCK_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	emit := func(f textBlockFixture) {
		t.Helper()
		want := expectedTextBlock(f)
		if got := observeTextBlock(f); got != want {
			t.Fatalf("profile %+v: got %q, want %q", f, got, want)
		}
		asInt := func(b bool) int {
			if b {
				return 1
			}
			return 0
		}
		fmt.Fprintf(out, "%d %d %d", asInt(f.present), asInt(f.buffer), f.width)
		field := func(raw string) {
			fmt.Fprintf(out, " %d", len(raw))
			for i := range len(raw) {
				fmt.Fprintf(out, " %d", raw[i])
			}
		}
		inline := func(body textBlockInline) {
			for _, s := range body {
				field(s)
			}
		}
		for _, s := range []string{f.prefix, f.codePrefix, f.scratch, f.output} {
			field(s)
		}
		fmt.Fprintf(out, " %d", f.kind)
		switch f.kind {
		case 1, 2:
			inline(f.body)
		case 3:
			field(f.code)
		case 4:
			fmt.Fprintf(out, " %d %d", asInt(f.force), len(f.items))
			for _, item := range f.items {
				if item == nil {
					fmt.Fprint(out, " 0")
					continue
				}
				fmt.Fprint(out, " 1")
				field(item.number)
				fmt.Fprintf(out, " %d", len(item.content))
				for _, part := range item.content {
					fmt.Fprintf(out, " %d", part.kind)
					if part.kind == 1 {
						inline(part.body)
					}
				}
			}
		}
		fmt.Fprintf(out, "~%s\n", want)
	}
	body := textBlockInline{"one ", "two", " three"}
	item := &textBlockItem{"01", []textBlockPart{{1, body}, {1, textBlockInline{"more", "", "!"}}}}
	for _, f := range []textBlockFixture{
		{}, {buffer: true, output: "old"}, {kind: -1, present: true, buffer: true, prefix: ">"},
		{kind: -2, present: true, buffer: true, prefix: ">"}, {kind: -3, present: true, buffer: true}, {kind: -4, present: true, buffer: true},
		{kind: 1, present: true, buffer: true, prefix: ">", body: body, width: 5},
		{kind: 2, present: true, buffer: true, prefix: ">", body: body, width: -1, scratch: "old "},
		{kind: 3, buffer: true, code: "\n\n"}, {kind: 3, buffer: true, code: "\nnonempty"},
		{kind: 3, present: true, buffer: true, code: "one\n\n  \nend\n", codePrefix: "C "},
		{kind: 4, present: true, buffer: true, items: []*textBlockItem{item, nil}},
		{kind: 4, present: true, buffer: true, items: []*textBlockItem{nil, item}},
		{kind: 4, present: true, buffer: true, items: []*textBlockItem{item, {content: []textBlockPart{{-1, body}}}}},
		{kind: 4, present: true, buffer: true, force: true, items: []*textBlockItem{item, {}, {content: []textBlockPart{{1, body}}}}, width: 7},
	} {
		emit(f)
	}
	phrases := []string{"", "a ", "\t", "long word", "α", "\u00a0", "\xff", "\xc2", "\xa0x", "a\n", "\n\n"}
	for _, seed := range []uint64{17, 2718, 65537} {
		r := rand.New(rand.NewPCG(seed, 0))
		phrase := func() string { return phrases[r.IntN(len(phrases))] }
		inline := func() textBlockInline { return textBlockInline{phrase(), phrase(), phrase()} }
		for range 20000 {
			f := textBlockFixture{present: r.IntN(10) != 0, buffer: r.IntN(9) != 0, force: r.IntN(2) != 0,
				width: r.IntN(20) - 3, kind: r.IntN(9) - 4, prefix: phrase(), codePrefix: phrase(), scratch: phrase(),
				output: phrase(), code: phrase() + phrase(), body: inline()}
			if f.kind == 4 {
				f.items = make([]*textBlockItem, r.IntN(5))
				for i := range f.items {
					if r.IntN(12) == 0 {
						continue
					}
					item := &textBlockItem{number: []string{"", "1", "123", "007"}[r.IntN(4)]}
					for range r.IntN(4) {
						tag := 1
						if r.IntN(10) == 0 {
							tag = r.IntN(2) - 1
						}
						item.content = append(item.content, textBlockPart{tag, inline()})
					}
					f.items[i] = item
				}
			}
			emit(f)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}
