package comment

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

type goleanLinkedNode struct {
	Kind, Body, URL, Recv, Name string
	Label                       []goleanLinkedNode
}

type goleanLinkedOutcome struct {
	Panic bool
	Nodes []goleanLinkedNode
	Used  uint
}

type goleanLinkedFixture struct {
	Mode    int
	Earlier bool
	Input   string
	Want    goleanLinkedOutcome
}

func goleanLinkedNodes(t *testing.T, raw []Text) []goleanLinkedNode {
	t.Helper()
	if raw == nil {
		return nil
	}
	nodes := make([]goleanLinkedNode, len(raw))
	for i, text := range raw {
		switch v := text.(type) {
		case Plain:
			nodes[i] = goleanLinkedNode{Kind: "p", Body: string(v)}
		case Italic:
			nodes[i] = goleanLinkedNode{Kind: "i", Body: string(v)}
		case *Link:
			children := goleanLinkedNodes(t, v.Text)
			if v.Auto {
				if len(children) != 1 || (children[0].Kind != "p" && children[0].Kind != "i") {
					t.Fatalf("invalid automatic link %v", v)
				}
				nodes[i] = goleanLinkedNode{Kind: "l" + children[0].Kind, Body: children[0].Body, URL: v.URL}
			} else {
				nodes[i] = goleanLinkedNode{Kind: "el", URL: v.URL, Label: children}
			}
		case *DocLink:
			nodes[i] = goleanLinkedNode{Kind: "dl", URL: v.ImportPath, Recv: v.Recv, Name: v.Name,
				Label: goleanLinkedNodes(t, v.Text)}
		default:
			t.Fatalf("unexpected text node %T", text)
		}
	}
	return nodes
}

func observeGoLeanParseLinkedText(t *testing.T, f goleanLinkedFixture) (got goleanLinkedOutcome) {
	t.Helper()
	var d *parseDoc
	defs := []*LinkDef{
		{URL: "https://example.org/home"},
		{URL: "https://example.org/nested"},
		{URL: "https://example.org/sine", Used: f.Earlier},
	}
	if f.Mode != 0 {
		d = &parseDoc{lookupSym: func(recv, name string) bool {
			return recv == "" && name == "Go" || recv == "Type" && name == "Method"
		}}
		if f.Mode != 3 {
			d.links = map[string]*LinkDef{"Go home": defs[0], "Alias": defs[0], "": defs[0],
				"leftRight": defs[1], "math.Sin": defs[2], "Nil": nil}
		}
		if f.Mode != 1 {
			d.Parser = &Parser{Words: map[string]string{"Go": ""}, LookupPackage: func(name string) (string, bool) {
				if name == "guide" {
					return "example.org/doc", true
				}
				return "", false
			}}
		}
	}
	defer func() {
		got.Panic = recover() != nil
		for i, def := range defs {
			if def.Used {
				got.Used |= 1 << i
			}
		}
	}()
	got.Nodes = goleanLinkedNodes(t, d.parseLinkedText(f.Input))
	return got
}

func TestGoLeanDocCommentParseLinkedText(t *testing.T) {
	var cases []goleanLinkedFixture
	data, err := os.ReadFile(os.Getenv("GOLEAN_DOC_COMMENT_PARSE_LINKED_TEXT_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for i, test := range cases {
		if got := observeGoLeanParseLinkedText(t, test); !reflect.DeepEqual(got, test.Want) {
			t.Fatalf("case %d input %q: got %+v, want %+v", i, test.Input, got, test.Want)
		}
	}
	t.Logf("%d pinned parseLinkedText cases", len(cases))
}
