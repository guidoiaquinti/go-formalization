package comment

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

func parserParseBytes(text string) string {
	out := make([]string, len(text))
	for i := range len(text) {
		out[i] = strconv.Itoa(int(text[i]))
	}
	return strings.Join(out, ",")
}

func parserParseParagraph(t *testing.T, text []Text, sep string) string {
	t.Helper()
	if text == nil {
		return "nil"
	}
	out := make([]string, 0, len(text))
	for _, node := range text {
		switch node := node.(type) {
		case Plain:
			out = append(out, "p:"+parserParseBytes(string(node)))
		case Italic:
			out = append(out, "i:"+parserParseBytes(string(node)))
		case *Link:
			label := parserParseParagraph(t, node.Text, "|")
			if node.Auto {
				if len(node.Text) != 1 || !(strings.HasPrefix(label, "p:") || strings.HasPrefix(label, "i:")) {
					t.Fatalf("unexpected auto-link label %v", node.Text)
				}
				out = append(out, "l"+label+":"+parserParseBytes(node.URL))
			} else {
				out = append(out, "el:"+parserParseBytes(node.URL)+":"+label)
			}
		case *DocLink:
			out = append(out, "dl:"+parserParseBytes(node.ImportPath)+":"+parserParseBytes(node.Recv)+":"+
				parserParseBytes(node.Name)+":"+parserParseParagraph(t, node.Text, "|"))
		default:
			t.Fatalf("unexpected text node %T", node)
		}
	}
	return strings.Join(out, sep)
}

func parserParseDocument(t *testing.T, document *Doc) string {
	t.Helper()
	blocks := make([]string, 0, len(document.Content))
	for _, block := range document.Content {
		switch b := block.(type) {
		case *Paragraph:
			blocks = append(blocks, "P"+parserParseParagraph(t, b.Text, ";"))
		case *Code:
			blocks = append(blocks, "C"+parserParseBytes(b.Text))
		case *Heading:
			if len(b.Text) != 1 {
				t.Fatalf("unexpected heading text %v", b.Text)
			}
			body, ok := b.Text[0].(Plain)
			if !ok {
				t.Fatalf("heading has non-plain text %T", b.Text[0])
			}
			blocks = append(blocks, "H"+parserParseBytes(string(body)))
		case *List:
			items := make([]string, 0, len(b.Items))
			for _, item := range b.Items {
				paragraphs := make([]string, 0, len(item.Content))
				for _, c := range item.Content {
					p, ok := c.(*Paragraph)
					if !ok {
						t.Fatalf("list item has non-paragraph %T", c)
					}
					paragraphs = append(paragraphs, parserParseParagraph(t, p.Text, ";"))
				}
				items = append(items, parserParseBytes(item.Number)+":"+strings.Join(paragraphs, "~"))
			}
			blocks = append(blocks, fmt.Sprintf("L%t:%t:%s", b.ForceBlankBefore, b.ForceBlankBetween, strings.Join(items, "/")))
		default:
			t.Fatalf("unexpected block %T", block)
		}
	}
	definitions := make([]string, 0, len(document.Links))
	for _, link := range document.Links {
		definitions = append(definitions, fmt.Sprintf("%s:%s:%t", parserParseBytes(link.Text), parserParseBytes(link.URL), link.Used))
	}
	return strings.Join(blocks, "#") + "@" + strings.Join(definitions, ";")
}

func TestGoLeanParserParse(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_DOC_PARSER_PARSE_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	defaults := &Parser{}
	custom := &Parser{
		Words:         map[string]string{"Go": "", "Ref": "https://example.org/ref"},
		LookupPackage: func(name string) (string, bool) { return "example.org/doc", name == "guide" },
		LookupSym: func(recv, name string) bool {
			return recv == "" && name == "Go" || recv == "Type" && name == "Method"
		},
	}
	emit := func(mode int, input string, want string) {
		t.Helper()
		parser := []*Parser{nil, defaults, custom}[mode]
		var document *Doc
		panicked := func() (panicked bool) {
			defer func() { panicked = recover() != nil }()
			document = parser.Parse(input)
			return false
		}()
		got := "panic"
		if !panicked {
			got = parserParseDocument(t, document)
		}
		if want != "" && got != want {
			t.Fatalf("mode %d input %q: got %q; want %q", mode, input, got, want)
		}
		fmt.Fprintf(out, "%d %d", strconv.IntSize, mode)
		for i := range len(input) {
			fmt.Fprintf(out, " %d", input[i])
		}
		fmt.Fprintf(out, "=%s\n", got)
	}
	emit(0, "", "panic")
	emit(0, "plain", "panic")
	emit(1, "", "@")
	emit(1, " \n\t\n", "@")
	emit(1, "A\n\n# Head [A]", "Pp:65#H72,101,97,100,32,91,65,93@")
	emit(1, "See [A].\n\n[A]: https://first\n[A]: https://second", "")
	emit(1, "[A]: https://first\n\n[A]\n\n[A]: https://second", "")
	emit(1, "[A]: https://a\nnot a definition\n\n[A]", "")
	emit(1, "intro.\n\nTitle\n\nsecond paragraph.", "")
	emit(1, "\n   intro.\n\n\t  code\n\t  next\n\n  end.", "")
	emit(1, "intro.\n\n  - item [A]\n  - second\n\n[A]: https://a", "")
	emit(1, "intro.\n  1. first\n\n     second paragraph\n  3. last", "")
	emit(2, "[guide.X], [Type.Method], [Go] and Go Ref.", "")
	emit(2, "[Go]\n\n[Go]: https://override", "")
	emit(1, "https://example.org/a. \x00", "")
	emit(1, "start\xff\ncontinued", "")
	for _, seed := range []uint64{17, 2718, 65537} {
		random := rand.New(rand.NewPCG(seed, 0))
		parts := []string{
			"Text [A] and [B].", "[A]: https://a", "[A]: https://alternate\n[B]: https://b",
			"  - bullet [A]\n  - second [Go]", "  1. first\n\n     [B]\n  3. third",
			"intro.\n\tcode [A]\n\tmore", "# Heading [A]", "Title\n\nplain text.",
			"[guide.X], [Type.Method] and [Go].", "text https://example.org/a. End",
			"bad\xff [A\tB]\ncontinued.", "[B]: noscheme\nrest of text", "Go Ref",
		}
		for range 20_000 {
			chunks := make([]string, random.IntN(7))
			for i := range chunks {
				chunks[i] = parts[random.IntN(len(parts))]
			}
			emit(1+random.IntN(2), strings.Join(chunks, "\n\n"), "")
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}
