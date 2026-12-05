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

func TestGoLeanHTMLBlock(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_DOC_HTML_BLOCK_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	emit := func(block Block, prefix string, tight bool, level int, id *string) {
		t.Helper()
		printer := &htmlPrinter{Printer: &Printer{HeadingLevel: level}, tight: tight}
		if id != nil {
			printer.HeadingID = func(*Heading) string { return *id }
		}
		var raw strings.Builder
		writeBytes := func(text string) {
			for i := range len(text) {
				fmt.Fprintf(&raw, " %d", text[i])
			}
		}
		writeInline := func(inline []Text) {
			for _, text := range inline {
				switch text := text.(type) {
				case Plain:
					raw.WriteString(" -2 0")
					writeBytes(string(text))
				case Italic:
					raw.WriteString(" -2 1")
					writeBytes(string(text))
				default:
					t.Fatalf("unsupported fixture inline %T", text)
				}
			}
		}
		kind := 0
		switch block.(type) {
		case *Paragraph:
			kind = 1
		case *Heading:
			kind = 2
		case *Code:
			kind = 3
		case *List:
			kind = 4
		}
		tightFlag := 0
		if tight {
			tightFlag = 1
		}
		fmt.Fprintf(&raw, "%d %d %d %d", kind, tightFlag, level, len(prefix))
		writeBytes(prefix)
		switch block := block.(type) {
		case *Paragraph:
			writeInline(block.Text)
		case *Heading:
			headingID := printer.headingID(block)
			fmt.Fprintf(&raw, " %d", len(headingID))
			writeBytes(headingID)
			writeInline(block.Text)
		case *Code:
			writeBytes(block.Text)
		case *List:
			force := 0
			if block.ForceBlankBetween {
				force = 1
			}
			fmt.Fprintf(&raw, " %d", force)
			for _, item := range block.Items {
				raw.WriteString(" -4")
				writeBytes(item.Number)
				for _, paragraph := range item.Content {
					raw.WriteString(" -3")
					writeInline(paragraph.(*Paragraph).Text)
				}
			}
		}
		var buffer bytes.Buffer
		buffer.WriteString(prefix)
		printer.block(&buffer, block)
		output := buffer.Bytes()
		wire := make([]string, len(output))
		for i, b := range output {
			wire[i] = strconv.Itoa(int(b))
		}
		fmt.Fprintf(out, "%s~%t:%s\n", raw.String(), printer.tight, strings.Join(wire, ","))
	}
	p := func(text string) *Paragraph {
		return &Paragraph{Text: []Text{Plain(text), Italic(" italic ")}}
	}
	item := func(number string, contents ...Block) *ListItem {
		return &ListItem{Number: number, Content: contents}
	}
	list := func(force bool, items ...*ListItem) *List {
		return &List{ForceBlankBetween: force, Items: items}
	}
	customID, emptyID := "docs-α&more", ""
	heading := &Heading{Text: []Text{Plain("Title & detail"), Italic(" α")}}
	emit(nil, "", false, 0, nil)
	emit(p("& operators"), "prefix:", false, 0, nil)
	emit(p("tight"), "prefix:", true, 0, nil)
	emit(&Paragraph{}, "", true, 0, nil)
	emit(heading, "", false, 0, nil)
	emit(heading, "prior:", true, 5, &customID)
	emit(heading, "", false, -1, &emptyID)
	emit(&Code{Text: "x < y\n"}, "prior:", false, 0, nil)
	emit(&Code{}, "", true, 0, nil)
	emit(list(false, item("", p("one")), item("", p("two"))), "", true, 0, nil)
	emit(list(false, item("", p("one"), p("two")), item("", p("three"))), "", false, 0, nil)
	emit(list(true, item("", p("one")), item("", p("two"))), "", true, 0, nil)
	emit(list(false, item("9", p("one")), item("10", p("two")), item("19", p("three"))), "", true, 0, nil)
	emit(list(false, item("99", p("one")), item("100"), item("012", p("three"))), "", false, 0, nil)
	alphabet := []rune("ab Ω日<>&'\"\t\n019")
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		raw := func() string {
			data := make([]rune, rng.IntN(10))
			for i := range data {
				data[i] = alphabet[rng.IntN(len(alphabet))]
			}
			return string(data)
		}
		text := func() []Text {
			var inline []Text
			for range rng.IntN(4) {
				value := raw()
				if rng.IntN(2) == 0 {
					inline = append(inline, Plain(value))
				} else {
					inline = append(inline, Italic(value))
				}
			}
			return inline
		}
		for range 17_000 {
			tight, level := rng.IntN(2) != 0, rng.IntN(9)-2
			prefix := raw()
			var block Block
			var id *string
			switch rng.IntN(4) {
			case 0:
				block = &Paragraph{Text: text()}
			case 1:
				block = &Heading{Text: text()}
				if rng.IntN(2) == 0 {
					value := raw()
					id = &value
				}
			case 2:
				block = &Code{Text: raw()}
			case 3:
				ordered := rng.IntN(2) == 0
				items := make([]*ListItem, 1+rng.IntN(5))
				number := 1 + rng.IntN(105)
				for i := range items {
					items[i] = &ListItem{}
					if ordered {
						items[i].Number = strconv.Itoa(number)
						number += 1 + rng.IntN(4)
					}
					for range rng.IntN(4) {
						items[i].Content = append(items[i].Content, &Paragraph{Text: text()})
					}
				}
				block = list(rng.IntN(4) == 0, items...)
			}
			emit(block, prefix, tight, level, id)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
