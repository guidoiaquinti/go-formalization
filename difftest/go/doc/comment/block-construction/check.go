package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"unicode"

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
	headings, codes := boundaries()
	for _, seed := range []uint64{17, 103, 2027} {
		r := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			headings = append(headings, fixture{Receiver: r.IntN(2) == 0, Heading: true, Line: randomBytes(r)})
			codes = append(codes, randomInput(r))
		}
	}
	inputs := append(headings, codes...)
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
	dir, err := os.MkdirTemp("", "golean-block-construction-")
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
	if err := os.Setenv("GOLEAN_DOC_BLOCK_CONSTRUCTION_CASES", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_DOC_BLOCK_CONSTRUCTION_CASES")
	const overlay = "difftest/go/doc/comment/block-construction/testdata/fixture_test.go"
	if err := check.TestInPackage("go/doc/comment", "TestGoLeanBlockConstruction", overlay); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-doc-comment-block-construction", len(cases), strings.NewReader(rows.String())) {
		if got != cases[i].Want {
			return fmt.Errorf("case %d %+v: Lean = %q, want %q", i, cases[i].Input, got, cases[i].Want)
		}
	}
	fmt.Printf("go/doc/comment.parseDoc.heading: %d profiles agreed; parseDoc.code: %d profiles agreed\n", len(headings), len(codes))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

type fixture struct {
	Receiver bool
	Heading  bool
	Line     []byte
	Lines    [][]byte
}

func render(tag, text string) string {
	var row strings.Builder
	row.WriteString(tag)
	for i := range len(text) {
		fmt.Fprintf(&row, " %d", text[i])
	}
	return row.String()
}

func expected(f fixture) string {
	if f.Heading {
		if len(f.Line) == 0 {
			return "panic"
		}
		// Trim a suffix after removing one byte even when it splits a rune.
		return render("heading plain", strings.TrimFunc(string(f.Line[1:]), unicode.IsSpace))
	}

	// The first pass ignores only exact empty or LF lines.
	i, j := 0, len(f.Lines)
	for i < j && (len(f.Lines[i]) == 0 || string(f.Lines[i]) == "\n") {
		i++
	}
	for i < j && (len(f.Lines[j-1]) == 0 || string(f.Lines[j-1]) == "\n") {
		j--
	}
	if i == j {
		return "code"
	}
	lines := f.Lines[i:j]
	first := string(lines[0])
	prefix := 0
	for prefix < len(first) && (first[prefix] == ' ' || first[prefix] == '\t') {
		prefix++
	}
	for _, raw := range lines[1:] {
		line := string(raw)
		if line == "" || line == "\n" {
			continue
		}
		pos := 0
		for pos < prefix && pos < len(line) && first[pos] == line[pos] {
			pos++
		}
		prefix = pos
	}
	contents := make([]string, len(lines))
	for k, raw := range lines {
		line := string(raw)
		if strings.HasPrefix(line, first[:prefix]) {
			line = line[prefix:]
		}
		if strings.TrimSpace(line) != "" {
			contents[k] = line
		}
	}
	i, j = 0, len(contents)
	for i < j && contents[i] == "" {
		i++
	}
	for i < j && contents[j-1] == "" {
		j--
	}
	var out strings.Builder
	for _, line := range contents[i:j] {
		out.WriteString(line)
		out.WriteByte('\n')
	}
	return render("code", out.String())
}

func writeRow(row *strings.Builder, f fixture) {
	receiver := 0
	if f.Receiver {
		receiver = 1
	}
	if f.Heading {
		fmt.Fprintf(row, "0 %d", receiver)
		for _, b := range f.Line {
			fmt.Fprintf(row, " %d", b)
		}
		return
	}
	fmt.Fprintf(row, "1 %d ", receiver)

	fmt.Fprint(row, len(f.Lines))
	for _, line := range f.Lines {
		fmt.Fprintf(row, " %d", len(line))
		for _, b := range line {
			fmt.Fprintf(row, " %d", b)
		}
	}
}

func boundaries() (headings, codes []fixture) {
	alphabet := []string{"", "\n", " ", "\t", "\r\n", "\u0085", "\u00a0", "\u2003", "\u200b", "\t alpha", "\t beta", " beta", " \tq", "\x00", "\xff"}
	for _, receiver := range []bool{false, true} {
		codes = append(codes, fixture{Receiver: receiver}, fixture{Receiver: receiver, Lines: [][]byte{}})
		headings = append(headings, fixture{Receiver: receiver, Heading: true})
		for b := range 256 {
			headings = append(headings, fixture{Receiver: receiver, Heading: true, Line: []byte{byte(b)}})
			for _, tail := range alphabet {
				headings = append(headings, fixture{Receiver: receiver, Heading: true, Line: append([]byte{byte(b)}, tail...)})
			}
		}
		for _, a := range alphabet {
			codes = append(codes, fixture{Receiver: receiver, Lines: [][]byte{[]byte(a)}})
			for _, b := range alphabet {
				for _, c := range alphabet {
					codes = append(codes, fixture{Receiver: receiver, Lines: [][]byte{[]byte(a), []byte(b), []byte(c)}})
				}
			}
		}
	}
	return headings, codes
}

func randomInput(r *rand.Rand) fixture {
	lines := make([][]byte, r.IntN(9))
	shared := []byte(strings.Repeat(" \t", r.IntN(3)))
	for i := range lines {
		lines[i] = randomBytes(r)
		if r.IntN(4) == 0 {
			lines[i] = append(append([]byte(nil), shared...), lines[i]...)
		}
	}
	return fixture{Receiver: r.IntN(2) == 0, Lines: lines}
}
