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

type plainTextSample struct {
	kind     int
	raw      string
	children []plainTextSample
}

type printerTextFixture struct {
	present, buffer                 bool
	width                           int
	prefix, indent, scratch, output string
	text                            []plainTextSample
}

func makePlainText(samples []plainTextSample) []Text {
	var text []Text
	for _, node := range samples {
		switch node.kind {
		case 1:
			text = append(text, Plain(node.raw))
		case 2:
			text = append(text, Italic(node.raw))
		case 3:
			text = append(text, &Link{Text: makePlainText(node.children), URL: "https://example.org"})
		case 4:
			text = append(text, &DocLink{Text: makePlainText(node.children), ImportPath: "example.org/doc", Name: "Ignored"})
		default:
			text = append(text, nil)
		}
	}
	return text
}

func printerTextWire(text string) string {
	parts := make([]string, len(text))
	for i := range len(text) {
		parts[i] = strconv.Itoa(int(text[i]))
	}
	return strings.Join(parts, ",")
}

func observePrinterText(f printerTextFixture) (result string) {
	var printer *textPrinter
	var output *bytes.Buffer
	if f.present {
		printer = &textPrinter{prefix: f.prefix, width: f.width}
		printer.long.WriteString(f.scratch)
	}
	if f.buffer {
		output = bytes.NewBufferString("read!" + f.output)
		output.Next(len("read!"))
	}
	defer func() {
		status, scratch, final := "ok", "nil", "nil"
		if recover() != nil {
			status = "panic"
		}
		if printer != nil {
			scratch = printerTextWire(printer.long.String())
		}
		if output != nil {
			final = printerTextWire(output.String())
		}
		result = status + ":" + scratch + ":" + final
	}()
	printer.text(output, f.indent, makePlainText(f.text))
	return
}

// expectedPrinterText uses the pinned wrap only for the delegated
// break positions, then independently joins normalized fields and lines.
func expectedPrinterText(f printerTextFixture) string {
	if !f.present {
		if !f.buffer {
			return "panic:nil:nil"
		}
		return "panic:nil:" + printerTextWire(f.output)
	}
	if !f.buffer {
		return "panic::nil"
	}
	var segment strings.Builder
	segment.WriteString(f.scratch)
	var flatten func([]plainTextSample)
	flatten = func(nodes []plainTextSample) {
		for _, node := range nodes {
			if node.kind == 1 || node.kind == 2 {
				segment.WriteString(node.raw)
			}
			flatten(node.children)
		}
	}
	flatten(f.text)
	words := strings.Fields(segment.String())
	cuts := []int{0, len(words)}
	if f.width >= 0 && len(words) != 0 {
		cuts = wrap(words, f.width-utf8.RuneCountInString(f.indent))
	}
	result := f.output
	for i := 1; i < len(cuts); i++ {
		if i > 1 {
			result += f.prefix + f.indent
		}
		result += strings.Join(words[cuts[i-1]:cuts[i]], " ")
		result = strings.TrimRight(result, " \t") + "\n"
	}
	return "ok::" + printerTextWire(result)
}

func TestGoLeanDocCommentTextPrinterText(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_DOC_COMMENT_TEXT_PRINTER_TEXT_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	emit := func(f printerTextFixture) {
		t.Helper()
		want := expectedPrinterText(f)
		if got := observePrinterText(f); got != want {
			t.Fatalf("profile %+v: got %q, want %q", f, got, want)
		}
		present, buffer := 0, 0
		if f.present {
			present = 1
		}
		if f.buffer {
			buffer = 1
		}
		fmt.Fprintf(out, "%d %d %d", present, buffer, f.width)
		field := func(raw string) {
			fmt.Fprintf(out, " %d", len(raw))
			for i := range len(raw) {
				fmt.Fprintf(out, " %d", raw[i])
			}
		}
		for _, raw := range []string{f.prefix, f.indent, f.scratch, f.output} {
			field(raw)
		}
		var writeText func([]plainTextSample)
		writeText = func(text []plainTextSample) {
			for _, node := range text {
				fmt.Fprintf(out, " %d", node.kind)
				if node.kind <= 2 {
					field(node.raw)
				}
				if node.kind == 3 || node.kind == 4 {
					writeText(node.children)
				}
			}
			fmt.Fprint(out, " 0")
		}
		writeText(f.text)
		fmt.Fprintf(out, "~%s\n", want)
	}
	line := []plainTextSample{{kind: 1, raw: "one "}, {kind: 2, raw: "two"},
		{kind: 3, children: []plainTextSample{{kind: 1, raw: " three"}}}}
	split := []plainTextSample{{kind: 1, raw: "\xc2"}, {kind: 2, raw: "\xa0two"}}
	for _, f := range []printerTextFixture{
		{}, {buffer: true, output: "old"},
		{present: true, scratch: "old scratch"},
		{present: true, buffer: true},
		{present: true, buffer: true, output: "old \t", text: []plainTextSample{{kind: 5}}},
		{present: true, buffer: true, width: -1, prefix: ">", indent: "   ", text: line},
		{present: true, buffer: true, width: 7, prefix: ">", indent: "   ", text: line},
		{present: true, buffer: true, width: 1, prefix: ">", indent: "  ", text: line},
		{present: true, buffer: true, width: 3, prefix: ">", indent: "\t", text: split},
		{present: true, buffer: true, width: 7, scratch: "start\u00a0", text: line},
		{present: true, buffer: true, width: 6, output: "existing", text: line},
		{present: true, buffer: true, width: 4, prefix: "界", indent: "界", text: line},
	} {
		emit(f)
	}
	phrases := []string{"", "\t  ", "Go", " doc. ", "foo\nbar", "α", "\u00a0·", "東京", "longword", "a,b", "🙂", "\xff"}
	prefixes := []string{"", " ", "> ", "→", "\t "}
	for _, seed := range []uint64{17, 2718, 65537} {
		random := rand.New(rand.NewPCG(seed, 0))
		var generate func(int) []plainTextSample
		generate = func(depth int) []plainTextSample {
			nodes := make([]plainTextSample, random.IntN(5))
			for i := range nodes {
				kind := 1 + random.IntN(5)
				if depth == 0 && (kind == 3 || kind == 4) {
					kind = 1
				}
				nodes[i].kind = kind
				if kind == 1 || kind == 2 {
					nodes[i].raw = phrases[random.IntN(len(phrases))]
				} else if kind == 3 || kind == 4 {
					nodes[i].children = generate(depth - 1)
				}
			}
			return nodes
		}
		for range 20000 {
			emit(printerTextFixture{present: random.IntN(16) != 0, buffer: random.IntN(15) != 0,
				width: random.IntN(26) - 4, prefix: prefixes[random.IntN(len(prefixes))],
				indent: prefixes[random.IntN(len(prefixes))], scratch: phrases[random.IntN(len(phrases))],
				output: phrases[random.IntN(len(phrases))], text: generate(2)})
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}
