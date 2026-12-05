package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode   int
	Before bool
	Lines  []string
}

type item struct {
	Number     string
	Paragraphs []string
}

type definition struct{ Text, URL string }

type outcome struct {
	Panic, Before, Between bool
	Items                  []item
	Definitions            []definition
	Index                  map[string]int
}

var markerPattern = regexp.MustCompile(`^(?:([0-9]+)[.)]|[•*+\-])[ \t]+(.+)$`)
var definitionPattern = regexp.MustCompile(`^\[(.*?)\]:[ \t]+((?:https?|ftp|file|gopher|mailto|nntp)://.+)$`)

func marker(line string) (number, body string, ok bool) {
	match := markerPattern.FindStringSubmatch(strings.TrimSpace(line))
	if match == nil {
		return "", strings.TrimSpace(line), false
	}
	return match[1], match[2], true
}

func extractGroups(lines []string) (numbers []string, groups [][][]string, blank bool) {
	first, _, _ := marker(lines[0])
	active := -1
	var text []string
	finish := func() {
		if active >= 0 && len(text) > 0 {
			groups[active] = append(groups[active], text)
		}
		text = nil
	}
	for _, line := range lines {
		number, body, ok := marker(line)
		if ok && (number != "") == (first != "") {
			finish()
			numbers = append(numbers, number)
			groups = append(groups, nil)
			active++
		} else {
			body = strings.TrimSpace(line)
		}
		if body == "" {
			blank = true
			finish()
		} else {
			text = append(text, body)
		}
	}
	finish()
	return
}

func expected(f fixture) outcome {
	var out outcome
	if f.Mode == 1 || f.Mode == 3 {
		out.Definitions = []definition{}
	}
	if f.Mode == 1 || f.Mode == 2 {
		out.Index = make(map[string]int)
	}
	if len(f.Lines) == 0 {
		out.Panic = true
		return out
	}

	numbers, groups, blank := extractGroups(f.Lines)
	for i, number := range numbers {
		item := item{Number: number}
		for _, group := range groups[i] {
			var defs []definition
			for _, line := range group {
				if match := definitionPattern.FindStringSubmatch(line); match != nil {
					defs = append(defs, definition{match[1], match[2]})
				}
			}
			if len(defs) != len(group) {
				item.Paragraphs = append(item.Paragraphs, strings.Join(group, "\n"))
				continue
			}
			for _, def := range defs {
				if out.Definitions == nil {
					out.Panic, out.Items = true, nil
					return out
				}
				index := len(out.Definitions)
				out.Definitions = append(out.Definitions, def)
				if _, exists := out.Index[def.Text]; !exists {
					if out.Index == nil {
						out.Panic, out.Items = true, nil
						return out
					}
					out.Index[def.Text] = index
				}
			}
		}
		out.Items = append(out.Items, item)
	}
	out.Before, out.Between = f.Before, blank
	return out
}

func wire(value string) string {
	var out strings.Builder
	out.WriteByte('x')
	for i := range len(value) {
		fmt.Fprintf(&out, ",%d", value[i])
	}
	return out.String()
}

func render(out outcome, mode int) string {
	var row strings.Builder
	if out.Panic {
		fmt.Fprint(&row, "panic")
	} else {
		fmt.Fprintf(&row, "ok:%t:%t", out.Before, out.Between)
		for _, item := range out.Items {
			fmt.Fprint(&row, ";", wire(item.Number))
			for _, para := range item.Paragraphs {
				fmt.Fprint(&row, "/", wire(para))
			}
		}
	}
	if mode == 0 {
		return row.String() + " no-receiver"
	}
	if out.Definitions == nil {
		fmt.Fprint(&row, " no-doc")
	} else {
		fmt.Fprint(&row, " doc")
		for _, def := range out.Definitions {
			fmt.Fprint(&row, ";", wire(def.Text), "/", wire(def.URL))
		}
	}
	if out.Index == nil {
		return row.String() + " no-map"
	}
	fmt.Fprint(&row, " map")
	var entries []string
	for key, id := range out.Index {
		entries = append(entries, wire(key)+"="+strconv.Itoa(id))
	}
	slices.Sort(entries)
	for _, entry := range entries {
		fmt.Fprint(&row, ";", entry)
	}
	return row.String()
}

func compare() error {
	type row struct {
		Fixture fixture
		Want    outcome
	}
	var cases []row
	var lean strings.Builder
	add := func(f fixture) {
		cases = append(cases, row{f, expected(f)})
		before := 0
		if f.Before {
			before = 1
		}
		fmt.Fprintf(&lean, "%d %d", f.Mode, before)
		for _, line := range f.Lines {
			fmt.Fprintf(&lean, " %d", len(line))
			for i := range len(line) {
				fmt.Fprintf(&lean, " %d", line[i])
			}
		}
		lean.WriteByte('\n')
	}
	for _, f := range []fixture{
		{0, false, nil},
		{1, true, []string{}},
		{1, true, []string{"text", "continuation", "\t"}},
		{0, true, []string{"• one", " continued", "", "* two"}},
		{1, false, []string{"010. one", "- mixed", "009) two", "\u00a0", "after"}},
		{1, false, []string{"intro", "1. not matching", "- matching", "+ second"}},
		{1, true, []string{"- [x]: https://example.org", " [x]: https://other.example", "", "- final"}},
		{1, false, []string{"- [x]: https://example.org", "more text", "", "- final"}},
		{3, false, []string{"- [x]: https://example.org", "- final"}},
		{2, false, []string{"- [x]: https://example.org"}},
		{0, false, []string{"- [x]: https://example.org"}},
		{1, false, []string{"- no def", "", "- [x]: https://example.org", "", "- [x]: https://other.example"}},
	} {
		add(f)
	}
	seeds := []uint64{17, 2718, 65537}
	text := []string{"one", "second", " third ", "α", "résumé", "[x]: https://example.org", "[x]: https://other.example",
		"[y]: https://example.net", "[z]: unknown://example.net", "- no", "1. no", "", " ", "\t", "\u00a0"}
	prefix := []string{"", "\t", "  ", "- ", "+\t", "* ", "• ", "01. ", "2) ", "050.\t"}
	for _, seed := range seeds {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			f := fixture{Mode: random.IntN(4), Before: random.IntN(2) != 0}
			for range random.IntN(13) {
				f.Lines = append(f.Lines, prefix[random.IntN(len(prefix))]+text[random.IntN(len(text))])
			}
			add(f)
		}
	}
	dir, err := os.MkdirTemp("", "golean-doc-comment-parse-list-")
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
	const casesEnv = "GOLEAN_DOC_COMMENT_PARSE_LIST_CASES"
	if err := os.Setenv(casesEnv, path); err != nil {
		return err
	}
	defer os.Unsetenv(casesEnv)
	const fixture = "difftest/go/doc/comment/parse-list/testdata/parse_list_test.go"
	if err := check.TestInPackage("go/doc/comment", "TestGoLeanDocCommentParseList", fixture); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-doc-comment-parse-list", len(cases), strings.NewReader(lean.String())) {
		if want := render(cases[i].Want, cases[i].Fixture.Mode); got != want {
			return fmt.Errorf("case %d %+v: Lean returned %q, want %q", i, cases[i].Fixture, got, want)
		}
	}
	fmt.Printf("go/doc/comment.parseDoc.list: %d Go and Lean cases agree (PCG seeds %v, stream 0)\n", len(cases), seeds)
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
