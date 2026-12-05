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

type node struct {
	Kind, Body, URL, Recv, Name string
	Label                       []node
}

type outcome struct {
	Panic bool
	Nodes []node
	Used  uint
}

type fixture struct {
	Mode    int
	Earlier bool
	Input   string
	Want    outcome
}

func plain(body string) node  { return node{Kind: "p", Body: body} }
func italic(body string) node { return node{Kind: "i", Body: body} }
func explicit(url, label string) node {
	out := node{Kind: "el", URL: url}
	if label != "" {
		out.Label = []node{plain(label)}
	}
	return out
}
func doc(path, recv, name, label string) node {
	return node{Kind: "dl", URL: path, Recv: recv, Name: name, Label: []node{plain(label)}}
}

type scene struct {
	input string
	nodes []node
	used  uint
}

// Keep flush boundaries in the independent expectation. The separator is
// pushed as ordinary plain text between scenes, and neighboring plain text
// from the same source run is merged.
func compose(scenes []scene, earlier bool) fixture {
	f := fixture{Mode: 2, Earlier: earlier}
	if earlier {
		f.Want.Used = 4
	}
	var text strings.Builder
	push := func(n node) {
		out := f.Want.Nodes
		if n.Kind == "p" && len(out) > 0 && out[len(out)-1].Kind == "p" {
			out[len(out)-1].Body += n.Body
		} else {
			f.Want.Nodes = append(out, n)
		}
	}
	for i, scene := range scenes {
		if i != 0 {
			text.WriteString(" | ")
			push(plain(" | "))
		}
		text.WriteString(scene.input)
		for _, n := range scene.nodes {
			push(n)
		}
		f.Want.Used |= scene.used
	}
	f.Input = text.String()
	return f
}

func wire(value string) string {
	parts := make([]string, len(value))
	for i := range len(value) {
		parts[i] = strconv.Itoa(int(value[i]))
	}
	return strings.Join(parts, ",")
}

func renderNode(n node) string {
	label := func() string {
		if n.Label == nil {
			return "nil"
		}
		values := make([]string, len(n.Label))
		for i, child := range n.Label {
			values[i] = renderNode(child)
		}
		return strings.Join(values, "|")
	}
	switch n.Kind {
	case "p", "i":
		return n.Kind + ":" + wire(n.Body)
	case "lp", "li":
		return n.Kind + ":" + wire(n.Body) + ":" + wire(n.URL)
	case "el":
		return "el:" + wire(n.URL) + ":" + label()
	default:
		return "dl:" + wire(n.URL) + ":" + wire(n.Recv) + ":" + wire(n.Name) + ":" + label()
	}
}

func render(out outcome) string {
	var row strings.Builder
	if out.Panic {
		row.WriteString("panic")
	} else if out.Nodes == nil {
		row.WriteString("nil")
	} else {
		row.WriteString("ok")
		for _, n := range out.Nodes {
			row.WriteByte(';')
			row.WriteString(renderNode(n))
		}
	}
	row.WriteByte('@')
	var used []string
	for id := range 3 {
		if out.Used&(1<<id) != 0 {
			used = append(used, strconv.Itoa(id))
		}
	}
	row.WriteString(strings.Join(used, ","))
	return row.String()
}

func compare() error {
	const home = "https://example.org/home"
	const nested = "https://example.org/nested"
	const sine = "https://example.org/sine"
	scenes := []scene{
		{"[Go home]", []node{explicit(home, "Go home")}, 1},
		{"[Go\thome]", []node{explicit(home, "Go\thome")}, 1},
		{"[Go\nhome]", []node{explicit(home, "Go\nhome")}, 1},
		{"[Alias]", []node{explicit(home, "Alias")}, 1},
		{"[]", []node{explicit(home, "")}, 1},
		{"[math.Sin]", []node{explicit(sine, "math.Sin")}, 4},
		{"[left[Right]", []node{plain("[left"), explicit(nested, "Right")}, 2},
		{"[[Go]", []node{plain("["), doc("", "", "Go", "Go")}, 0},
		{"[Go]", []node{doc("", "", "Go", "Go")}, 0},
		{"[*Type.Method]", []node{doc("", "Type", "Method", "*Type.Method")}, 0},
		{"[guide.Name]", []node{doc("example.org/doc", "", "Name", "guide.Name")}, 0},
		{"[go/ast.Ident]", []node{doc("go/ast", "", "Ident", "go/ast.Ident")}, 0},
		{"[fmt]", []node{doc("fmt", "", "", "fmt")}, 0},
		{"[Missing]", []node{plain("[Missing]")}, 0},
		{"map[Go]Value", []node{plain("map["), italic("Go"), plain("]Value")}, 0},
		{"[ordinary prose]", []node{plain("[ordinary prose]")}, 0},
		{"https://example.org/guide", []node{{Kind: "lp", Body: "https://example.org/guide", URL: "https://example.org/guide"}}, 0},
		{"Go", []node{italic("Go")}, 0},
		{"plain prose α", []node{plain("plain prose α")}, 0},
	}
	cases := []fixture{
		{Mode: 0},
		{Mode: 0, Input: "]", Want: outcome{Nodes: []node{plain("]")}}},
		{Mode: 0, Input: "[missing]", Want: outcome{Panic: true}},
		{Mode: 1, Input: "word [Go home]", Want: outcome{Panic: true, Used: 1}},
		{Mode: 1, Input: "[Go home]", Want: outcome{Nodes: []node{explicit(home, "Go home")}, Used: 1}},
		{Mode: 1, Input: "[Go]", Want: outcome{Nodes: []node{doc("", "", "Go", "Go")}}},
		{Mode: 1, Input: "[math]", Want: outcome{Panic: true}},
		{Mode: 2, Input: "[Go home][Nil]", Want: outcome{Panic: true, Used: 1}},
		{Mode: 2, Input: "[Go home][Alias]", Want: outcome{Nodes: []node{explicit(home, "Go home"), explicit(home, "Alias")}, Used: 1}},
		{Mode: 2, Earlier: true, Input: "[Nil]", Want: outcome{Panic: true, Used: 4}},
		{Mode: 3, Input: "[math.Sin]", Want: outcome{Nodes: []node{doc("math", "", "Sin", "math.Sin")}}},
		{Mode: 3, Input: "prefix [unclosed", Want: outcome{Nodes: []node{plain("prefix [unclosed")}}},
	}
	seeds := []uint64{17, 2718, 65537}
	for _, seed := range seeds {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			var selected []scene
			for range random.IntN(10) {
				selected = append(selected, scenes[random.IntN(len(scenes))])
			}
			cases = append(cases, compose(selected, random.IntN(2) != 0))
		}
	}
	var lean strings.Builder
	for _, f := range cases {
		earlier := 0
		if f.Earlier {
			earlier = 1
		}
		fmt.Fprintf(&lean, "%d %d %d", strconv.IntSize, f.Mode, earlier)
		for i := range len(f.Input) {
			fmt.Fprintf(&lean, " %d", f.Input[i])
		}
		lean.WriteByte('\n')
	}
	dir, err := os.MkdirTemp("", "golean-doc-comment-parse-linked-text-")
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
	const casesEnv = "GOLEAN_DOC_COMMENT_PARSE_LINKED_TEXT_CASES"
	if err := os.Setenv(casesEnv, path); err != nil {
		return err
	}
	defer os.Unsetenv(casesEnv)
	const fixturePath = "difftest/go/doc/comment/parse-linked-text/testdata/parse_linked_text_test.go"
	if err := check.TestInPackage("go/doc/comment", "TestGoLeanDocCommentParseLinkedText", fixturePath); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-doc-comment-parse-linked-text", len(cases), strings.NewReader(lean.String())) {
		if want := render(cases[i].Want); got != want {
			return fmt.Errorf("case %d %+v: Lean returned %q, want %q", i, cases[i], got, want)
		}
	}
	fmt.Printf("go/doc/comment.parseDoc.parseLinkedText: %d Go and Lean cases agree (PCG seeds %v, stream 0)\n", len(cases), seeds)
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
