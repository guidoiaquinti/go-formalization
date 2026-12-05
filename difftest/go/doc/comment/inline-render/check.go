package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func randomBytes(r *rand.Rand) []byte {
	switch r.IntN(5) {
	case 0:
		return nil
	case 1:
		return []byte{'\n'}
	default:
		line := make([]byte, 1+r.IntN(18))
		alphabet := []byte{' ', '\t', '\r', '\n', 'x', 0x80, 0, 'y'}
		for i := range line {
			line[i] = alphabet[r.IntN(len(alphabet))]
		}
		if r.IntN(3) == 0 {
			line = append(line, byte(r.Uint32()))
		}
		return line
	}
}

func run() error {
	inputs := boundaries()
	for _, seed := range []uint64{17, 103, 2027} {
		r := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			inputs = append(inputs, randomInput(r, false), randomInput(r, true))
		}
	}
	type checked struct {
		Input fixture
		Want  string
	}
	cases := make([]checked, 0, len(inputs))
	var rows strings.Builder
	for _, f := range inputs {
		cases = append(cases, checked{f, expected(f)})
		writeRow(&rows, f)
		rows.WriteByte('\n')
	}
	dir, err := os.MkdirTemp("", "golean-inline-render-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "cases")
	data, err := json.Marshal(cases)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_DOC_INLINE_CASES", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_DOC_INLINE_CASES")
	const overlay = "difftest/go/doc/comment/inline-render/testdata/fixture_test.go"
	if err := check.TestInPackage("go/doc/comment", "TestGoLeanInlineRender", overlay); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-doc-comment-inline-render", len(cases), strings.NewReader(rows.String())) {
		if got != cases[i].Want {
			return fmt.Errorf("case %d %+v: Lean = %q, want %q", i, cases[i].Input, got, cases[i].Want)
		}
	}
	fmt.Printf("go/doc/comment.textPrinter.oneLongLine and mdPrinter.rawText: %d profiles agreed per declaration\n", len(cases)/2)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

type node struct {
	Kind  int
	Value []byte
	Body  []node
}

type fixture struct {
	Markdown, Buffer, Unread bool
	Printer                  int
	Initial                  []byte
	Text                     []node
}

func flag(ok bool) int {
	if ok {
		return 1
	}
	return 0
}

var escaped = strings.NewReplacer("\n", " ", "`", "\\`", "_", "\\_", "*", "\\*", "[", "\\[", "<", "\\<", "\\", "\\\\")
var urlEscaped = strings.NewReplacer("(", "%28", ")", "%29")

func expected(f fixture) string {
	var text strings.Builder
	text.Write(f.Initial)
	unread := f.Unread
	emit := func(s string) bool {
		if !f.Buffer {
			return false
		}
		text.WriteString(s)
		unread = false
		return true
	}
	var render func([]node) bool
	render = func(nodes []node) bool {
		for _, n := range nodes {
			s := string(n.Value)
			switch n.Kind {
			case 1, 2:
				if f.Markdown {
					s = escaped.Replace(s)
					if n.Kind == 2 {
						s = "*" + s + "*"
					}
				}
				if !emit(s) {
					return false
				}
			case 3, 4:
				if !f.Markdown {
					if !render(n.Body) {
						return false
					}
					continue
				}
				if n.Kind == 4 {
					switch f.Printer {
					case 0, 4:
						return false
					case 1:
						s = "#" + s
					case 2:
						s = ""
					case 3:
						s = "(" + s + ")"
					}
				}
				if n.Kind == 4 {
					s = urlEscaped.Replace(s)
				}
				bracketed := n.Kind == 3 || s != ""
				if bracketed && !emit("[") {
					return false
				}
				if !render(n.Body) {
					return false
				}
				if bracketed && !emit("]("+s+")") {
					return false
				}
			}
		}
		return true
	}
	ok := render(f.Text)
	if !f.Markdown && !ok {
		return "panic"
	}
	tag := "ok"
	if !ok {
		tag = "panic"
	}
	if !f.Buffer {
		if f.Markdown {
			return tag + " nil"
		}
		return "nil"
	}
	var row strings.Builder
	row.WriteString(tag)
	if f.Markdown {
		fmt.Fprintf(&row, " %d", flag(unread))
	}
	result := text.String()
	for i := range len(result) {
		fmt.Fprintf(&row, " %d", result[i])
	}
	return row.String()
}

func writeBytes(out *strings.Builder, value []byte) {
	fmt.Fprintf(out, " %d", len(value))
	for _, b := range value {
		fmt.Fprintf(out, " %d", b)
	}
}

func writeNodes(out *strings.Builder, nodes []node) {
	for _, n := range nodes {
		fmt.Fprintf(out, " %d", n.Kind)
		if n.Kind == 5 {
			continue
		}
		writeBytes(out, n.Value)
		if n.Kind >= 3 {
			writeNodes(out, n.Body)
		}
	}
	out.WriteString(" 0")
}

func writeRow(row *strings.Builder, f fixture) {
	fmt.Fprintf(row, "%d %d %d %d", flag(f.Markdown), f.Printer, flag(f.Buffer), flag(f.Unread))
	writeBytes(row, f.Initial)
	writeNodes(row, f.Text)
}

func boundaries() []fixture {
	trees := [][]node{
		nil, {{Kind: 5}}, {{Kind: 1}}, {{Kind: 2}}, {{Kind: 3}}, {{Kind: 4}}, {{Kind: 3, Value: []byte("(raw)"), Body: []node{{Kind: 4, Value: []byte("x(y)"), Body: []node{{Kind: 1, Value: []byte("first\n_")}}}}}},
		{{Kind: 1, Value: []byte("before")}, {Kind: 4, Value: []byte("x(y)")}, {Kind: 1, Value: []byte("after")}},
		{{Kind: 1, Value: []byte{0xce}}, {Kind: 2, Value: []byte{0xb1}}},
	}
	for b := range 256 {
		trees = append(trees, []node{{Kind: 1, Value: []byte{byte(b)}}})
	}
	var out []fixture
	for _, md := range []bool{false, true} {
		for mode := range 5 {
			for flags := range 4 {
				for _, tree := range trees {
					out = append(out, fixture{md, flags&1 != 0, flags&2 != 0, mode, []byte("prefix"), tree})
				}
			}
		}
	}
	return out
}

func randomTree(r *rand.Rand, depth int) []node {
	out := make([]node, r.IntN(4))
	for i := range out {
		kind := 1 + r.IntN(5)
		item := node{Kind: kind}
		if kind != 5 {
			item.Value = randomBytes(r)
		}
		if (kind == 3 || kind == 4) && depth > 0 {
			item.Body = randomTree(r, depth-1)
		}
		out[i] = item
	}
	return out
}

func randomInput(r *rand.Rand, md bool) fixture {
	return fixture{md, r.IntN(2) == 0, r.IntN(2) == 0, r.IntN(5), randomBytes(r), randomTree(r, 3)}
}
