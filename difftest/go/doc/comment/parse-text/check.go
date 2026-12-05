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

type node struct{ Kind, Body, URL string }
type outcome struct {
	Panic bool
	Nodes []node
}
type fixture struct {
	Mode, Prefix int
	Auto         bool
	Input        string
	Want         outcome
}

func plain(body string) node  { return node{"p", body, ""} }
func italic(body string) node { return node{"i", body, ""} }

type scene struct {
	input, plain string
	linked       []node
}

// compose uses spaces as token boundaries and coalesces only newly emitted plain text.
func compose(scenes []scene, mode, prefix int, auto bool) fixture {
	f := fixture{Mode: mode, Prefix: prefix, Auto: auto}
	var content strings.Builder
	var nodes []node
	push := func(n node) {
		if n.Kind == "p" {
			if n.Body == "" {
				return
			}
			if len(nodes) > 0 && nodes[len(nodes)-1].Kind == "p" {
				nodes[len(nodes)-1].Body += n.Body
				return
			}
		}
		nodes = append(nodes, n)
	}
	for i, scene := range scenes {
		if i != 0 {
			content.WriteString(" | ")
			push(plain(" | "))
		}
		content.WriteString(scene.input)
		if auto && len(scene.linked) > 0 && (mode == 3 || scene.linked[0].Kind == "lp") {
			for _, n := range scene.linked {
				push(n)
			}
		} else {
			push(plain(scene.plain))
		}
	}
	f.Input = content.String()
	switch prefix {
	case 1:
		f.Want.Nodes = []node{}
	case 2:
		f.Want.Nodes = []node{plain("earlier")}
	case 3:
		f.Want.Nodes = []node{italic("earlier")}
	}
	f.Want.Nodes = append(f.Want.Nodes, nodes...)
	return f
}

func wire(value string) string {
	parts := make([]string, len(value))
	for i := range len(value) {
		parts[i] = strconv.Itoa(int(value[i]))
	}
	return strings.Join(parts, ",")
}

func render(out outcome) string {
	if out.Panic {
		return "panic"
	}
	if out.Nodes == nil {
		return "nil"
	}
	var row strings.Builder
	row.WriteString("ok")
	for _, node := range out.Nodes {
		fmt.Fprint(&row, ";", node.Kind, ":", wire(node.Body))
		if node.Kind == "li" || node.Kind == "lp" {
			fmt.Fprint(&row, ":", wire(node.URL))
		}
	}
	return row.String()
}

func compare() error {
	url := "https://example.org/a(x)"
	guide := "https://example.org/guide"
	const ticks = "\x60\x60\x60"
	scenes := []scene{
		{"Go", "Go", []node{italic("Go")}},
		{"guide", "guide", []node{{"li", "guide", guide}}},
		{"Éclair", "Éclair", []node{italic("Éclair")}},
		{"Go2 _Go Go_ guidebook Gopher", "Go2 _Go Go_ guidebook Gopher", nil},
		{"plain prose", "plain prose", nil},
		{"αβγ", "αβγ", nil},
		{"\x60\x60quoted''", "“quoted”", nil},
		{"\x60\x60Go''", "“Go”", []node{plain("“"), italic("Go"), plain("”")}},
		{ticks + "code" + ticks, ticks + "code" + ticks, nil},
		{"[Go]", "[Go]", []node{plain("["), italic("Go"), plain("]")}},
		{url + ".", url + ".", []node{{"lp", url, url}, plain(".")}},
		{"ftp://x", "ftp://x", []node{{"lp", "ftp://x", "ftp://x"}}},
		{"http://example.org/guide, then", "http://example.org/guide, then",
			[]node{{"lp", "http://example.org/guide", "http://example.org/guide"}, plain(", then")}},
		{"http://example.org/a(unclosed", "http://example.org/a(unclosed",
			[]node{{"lp", "http://example.org/a", "http://example.org/a"}, plain("(unclosed")}},
		{"http://.example.org", "http://.example.org", nil},
	}
	cases := []fixture{
		{Mode: 0, Auto: true},
		{Mode: 1, Auto: true, Prefix: 1, Want: outcome{Nodes: []node{}}},
		{Mode: 0, Auto: true, Input: "Go", Want: outcome{Panic: true}},
		{Mode: 1, Auto: true, Input: "Go", Want: outcome{Panic: true}},
		{Mode: 0, Auto: false, Input: "Go", Want: outcome{Nodes: []node{plain("Go")}}},
		{Mode: 1, Auto: true, Input: url, Want: outcome{Nodes: []node{{"lp", url, url}}}},
		{Mode: 1, Auto: true, Input: url + " Go", Want: outcome{Panic: true}},
		{Mode: 0, Auto: false, Input: "word " + ticks + "\x60\x60", Want: outcome{Nodes: []node{plain("word " + ticks + "“")}}},
		{Mode: 0, Auto: false, Input: ticks + "\x60\x60", Want: outcome{Nodes: []node{plain(ticks + "\x60\x60")}}},
		{Mode: 0, Auto: false, Input: "''", Prefix: 2, Want: outcome{Nodes: []node{plain("earlier"), plain("”")}}},
	}
	seeds := []uint64{17, 2718, 65537}
	for _, seed := range seeds {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			var selected []scene
			for range random.IntN(10) {
				selected = append(selected, scenes[random.IntN(len(scenes))])
			}
			cases = append(cases, compose(selected, 2+random.IntN(2), random.IntN(4), random.IntN(2) != 0))
		}
	}
	var lean strings.Builder
	for _, f := range cases {
		auto := 0
		if f.Auto {
			auto = 1
		}
		fmt.Fprintf(&lean, "%d %d %d", f.Mode, f.Prefix, auto)
		for i := range len(f.Input) {
			fmt.Fprintf(&lean, " %d", f.Input[i])
		}
		lean.WriteByte('\n')
	}
	dir, err := os.MkdirTemp("", "golean-doc-comment-parse-text-")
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
	const casesEnv = "GOLEAN_DOC_COMMENT_PARSE_TEXT_CASES"
	if err := os.Setenv(casesEnv, path); err != nil {
		return err
	}
	defer os.Unsetenv(casesEnv)
	const fixturePath = "difftest/go/doc/comment/parse-text/testdata/parse_text_test.go"
	if err := check.TestInPackage("go/doc/comment", "TestGoLeanDocCommentParseText", fixturePath); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-doc-comment-parse-text", len(cases), strings.NewReader(lean.String())) {
		if want := render(cases[i].Want); got != want {
			return fmt.Errorf("case %d %+v: Lean returned %q, want %q", i, cases[i], got, want)
		}
	}
	fmt.Printf("go/doc/comment.parseDoc.parseText: %d Go and Lean cases agree (PCG seeds %v, stream 0)\n", len(cases), seeds)
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
