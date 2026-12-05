package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const (
	code = iota + 1
	heading
	list
	oldHeading
	paragraph
)

type interval struct{ Start, Stop, Kind int }

type fixture struct {
	Lines []string
	Want  []interval
}

func render(spans []interval) string {
	var row strings.Builder
	row.WriteString("ok")
	for _, span := range spans {
		fmt.Fprintf(&row, " %d:%d:%d", span.Start, span.Stop, span.Kind)
	}
	return row.String()
}

// appendBlock places a block with known relative spans after an isolated
// paragraph. A blank alone would not separate two indented blocks.
func appendBlock(f *fixture, blanks int, lines []string, spans ...interval) {
	if len(f.Lines) != 0 {
		at := len(f.Lines)
		f.Lines = append(f.Lines, "", "between blocks.")
		f.Want = append(f.Want, interval{at + 1, at + 2, paragraph})
	}
	for range blanks {
		f.Lines = append(f.Lines, "")
	}
	at := len(f.Lines)
	f.Lines = append(f.Lines, lines...)
	for _, span := range spans {
		f.Want = append(f.Want, interval{at + span.Start, at + span.Stop, span.Kind})
	}
}

func compare() error {
	cases := []fixture{
		{},
		{[]string{}, nil},
		{[]string{"", ""}, nil},
		{[]string{"# topic"}, []interval{{0, 1, heading}}},
		{[]string{"# topic", "continued"}, []interval{{0, 2, paragraph}}},
		{[]string{"# ", "", "text."}, []interval{{0, 1, paragraph}, {2, 3, paragraph}}},
		{[]string{"", "Topic", "", "text."}, []interval{{1, 2, oldHeading}, {3, 4, paragraph}}},
		{[]string{"Topic", "", "text."}, []interval{{0, 1, paragraph}, {2, 3, paragraph}}},
		{[]string{"\tcode", "", "\tcode", "", ""}, []interval{{0, 3, code}}},
		{[]string{"\tcode", "", "}"}, []interval{{0, 1, code}, {2, 3, paragraph}}},
		{[]string{"\tcode", "};", "more."}, []interval{{0, 2, code}, {2, 3, paragraph}}},
		{[]string{"func f() {", "\tbody", "}"}, []interval{{0, 3, code}}},
		{[]string{"intro.", "func f() {", "\tbody", "}", "after."}, []interval{{0, 1, paragraph}, {1, 4, code}, {4, 5, paragraph}}},
		{[]string{"intro.", "continued \\", "\tbody"}, []interval{{0, 1, paragraph}, {1, 3, code}}},
		{[]string{"intro.", "- item", "- second", "\twrap", "- third", "", "- paragraph"}, []interval{{0, 1, paragraph}, {1, 5, list}, {6, 7, paragraph}}},
		{[]string{"- first", "\twrap", "", "\twrap", "- paragraph"}, []interval{{0, 4, list}, {4, 5, paragraph}}},
		{[]string{"- first", "\t- second"}, []interval{{0, 1, paragraph}, {1, 2, list}}},
		{[]string{"\t- first", "- unindented"}, []interval{{0, 1, list}, {1, 2, paragraph}}},
		{[]string{"\u00a0text", "\tcode"}, []interval{{0, 1, paragraph}, {1, 2, code}}},
	}
	// Each opening line is first read as a paragraph then retried at the
	// same offset with indentation forced. It must still be emitted once.
	var repeated fixture
	for range 256 {
		appendBlock(&repeated, 1, []string{"func f() {", "\twork()", "}"}, interval{0, 3, code})
	}
	cases = append(cases, repeated)
	seeds := []uint64{17, 2718, 65537}
	for _, seed := range seeds {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			var f fixture
			for range 1 + random.IntN(7) {
				blanks := 1 + random.IntN(3)
				text := []string{"text.", "hello α.", "commentary.", "entrée.", "world."}[random.IntN(5)]
				indent := []string{" ", "  ", "\t", " \t"}[random.IntN(4)]
				marker := []string{"-", "+", "•", "*", "12.", "3)"}[random.IntN(6)]
				switch random.IntN(8) {
				case 0:
					appendBlock(&f, blanks, []string{text, "continued " + text}, interval{0, 2, paragraph})
				case 1:
					appendBlock(&f, blanks, []string{"# " + text}, interval{0, 1, heading})
				case 2:
					appendBlock(&f, blanks, []string{indent + text, "", indent + text}, interval{0, 3, code})
				case 3:
					appendBlock(&f, blanks, []string{indent + marker + " " + text, indent + "continued " + text}, interval{0, 2, list})
				case 4:
					appendBlock(&f, blanks, []string{"func f() {", indent + text, "}"}, interval{0, 3, code})
				case 5:
					appendBlock(&f, blanks, []string{text, marker + " " + text, indent + "wrap", marker + " " + text}, interval{0, 1, paragraph}, interval{1, 4, list})
				case 6:
					appendBlock(&f, blanks, []string{"Édition", "", text}, interval{0, 1, oldHeading}, interval{2, 3, paragraph})
				case 7:
					appendBlock(&f, blanks, []string{marker + " " + text, indent + "wrap", "", marker + " " + text}, interval{0, 2, list}, interval{3, 4, paragraph})
				}
			}
			for range random.IntN(4) {
				f.Lines = append(f.Lines, "")
			}
			cases = append(cases, f)
		}
	}

	var lean strings.Builder
	for _, f := range cases {
		fmt.Fprint(&lean, strconv.IntSize)
		for _, line := range f.Lines {
			fmt.Fprintf(&lean, " %d", len(line))
			for i := range len(line) {
				fmt.Fprintf(&lean, " %d", line[i])
			}
		}
		lean.WriteByte('\n')
	}
	dir, err := os.MkdirTemp("", "golean-doc-comment-parse-spans-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "cases.json")
	rows, err := json.Marshal(cases)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, rows, 0600); err != nil {
		return err
	}
	const casesEnv = "GOLEAN_DOC_COMMENT_PARSE_SPANS_CASES"
	if err := os.Setenv(casesEnv, path); err != nil {
		return err
	}
	defer os.Unsetenv(casesEnv)
	const fixture = "difftest/go/doc/comment/parse-spans/testdata/parse_spans_test.go"
	if err := check.TestInPackage("go/doc/comment", "TestGoLeanDocCommentParseSpans", fixture); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-doc-comment-parse-spans", len(cases), strings.NewReader(lean.String())) {
		if want := render(cases[i].Want); got != want {
			return fmt.Errorf("case %d %q: Lean returned %q, want %q", i, cases[i].Lines, got, want)
		}
	}
	fmt.Printf("go/doc/comment.parseSpans: %d Go and Lean cases agree (PCG seeds %v, stream 0)\n", len(cases), seeds)
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
