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
		alphabet := []byte(" \t\r\nabc<>&\"'_`*[]\\\x80\x00")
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
	dir, err := os.MkdirTemp("", "golean-comment-escape-")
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
	if err := os.Setenv("GOLEAN_DOC_ESCAPE_CASES", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_DOC_ESCAPE_CASES")
	const overlay = "difftest/go/doc/comment/escape/testdata/fixture_test.go"
	if err := check.TestInPackage("go/doc/comment", "TestGoLeanEscape", overlay); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-doc-comment-escape", len(cases), strings.NewReader(rows.String())) {
		if got != cases[i].Want {
			return fmt.Errorf("case %d %+v: Lean = %q, want %q", i, cases[i].Input, got, cases[i].Want)
		}
	}
	fmt.Printf("go/doc/comment.htmlPrinter.escape and mdPrinter.escape: %d profiles agreed per declaration\n", len(cases)/2)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

type fixture struct {
	Markdown, Receiver, Buffer, CanUnread bool
	Content, Text                         []byte
}

var htmlEscape = strings.NewReplacer("<", "&lt;", ">", "&gt;", "&", "&amp;", "\"", "&quot;", "'", "&apos;")
var markdownEscape = strings.NewReplacer("\n", " ", "`", "\\`", "_", "\\_", "*", "\\*", "[", "\\[", "<", "\\<", "\\", "\\\\")

func flag(yes bool) int {
	if yes {
		return 1
	}
	return 0
}

func expected(f fixture) string {
	if !f.Buffer {
		return "panic"
	}
	replace := htmlEscape
	if f.Markdown {
		replace = markdownEscape
	}
	var out strings.Builder
	out.WriteString("ok 0")
	for _, text := range []string{string(f.Content), replace.Replace(string(f.Text))} {
		for i := range len(text) {
			fmt.Fprintf(&out, " %d", text[i])
		}
	}
	return out.String()
}

func writeRow(row *strings.Builder, f fixture) {
	fmt.Fprintf(row, "%d %d %d %d %d", flag(f.Markdown), flag(f.Receiver), flag(f.Buffer), flag(f.CanUnread), len(f.Content))
	for _, part := range [][]byte{f.Content, f.Text} {
		for _, b := range part {
			fmt.Fprintf(row, " %d", b)
		}
	}
}

func boundaries() []fixture {
	var out []fixture
	for _, markdown := range []bool{false, true} {
		for flags := range 8 {
			f := fixture{markdown, flags&1 != 0, flags&2 != 0, flags&4 != 0, []byte("existing"), nil}
			for _, example := range []string{"", "x < y & 'a' \"b\" > z", "dos\r\nline", "_value_ and * words", "[name] `code` \\path", "&&lt;", "<a & b>", "é\x80"} {
				f.Text = []byte(example)
				out = append(out, f)
			}
			for b := range 256 {
				f.Text = []byte{byte(b)}
				out = append(out, f)
			}
		}
	}
	return out
}

func randomInput(r *rand.Rand, markdown bool) fixture {
	return fixture{markdown, r.IntN(2) == 0, r.IntN(2) == 0, r.IntN(2) == 0, randomBytes(r), randomBytes(r)}
}
