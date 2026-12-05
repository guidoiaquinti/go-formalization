package comment

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

type goleanTextNode struct{ Kind, Body, URL string }

type goleanTextOutcome struct {
	Panic bool
	Nodes []goleanTextNode
}

type goleanTextFixture struct {
	Mode, Prefix int
	Auto         bool
	Input        string
	Want         goleanTextOutcome
}

func observeGoLeanParseText(t *testing.T, f goleanTextFixture) (got goleanTextOutcome) {
	t.Helper()
	var d *parseDoc
	if f.Mode != 0 {
		d = &parseDoc{}
		if f.Mode >= 2 {
			d.Parser = &Parser{}
		}
		if f.Mode == 3 {
			d.Words = map[string]string{
				"Go": "", "guide": "https://example.org/guide", "Éclair": "",
				"https://example.org/a(x)": "https://example.net/replacement",
			}
		}
	}
	var prefix []Text
	switch f.Prefix {
	case 1:
		prefix = []Text{}
	case 2:
		prefix = []Text{Plain("earlier")}
	case 3:
		prefix = []Text{Italic("earlier")}
	}
	defer func() { got.Panic = recover() != nil }()
	out := d.parseText(prefix, f.Input, f.Auto)
	if out != nil {
		got.Nodes = make([]goleanTextNode, len(out))
	}
	for i, text := range out {
		switch v := text.(type) {
		case Plain:
			got.Nodes[i] = goleanTextNode{Kind: "p", Body: string(v)}
		case Italic:
			got.Nodes[i] = goleanTextNode{Kind: "i", Body: string(v)}
		case *Link:
			if !v.Auto || len(v.Text) != 1 {
				t.Fatalf("%+v: invalid auto link %+v", f, v)
			}
			switch label := v.Text[0].(type) {
			case Plain:
				got.Nodes[i] = goleanTextNode{"lp", string(label), v.URL}
			case Italic:
				got.Nodes[i] = goleanTextNode{"li", string(label), v.URL}
			default:
				t.Fatalf("%+v: unexpected link label %T", f, label)
			}
		default:
			t.Fatalf("%+v: unexpected node %T", f, text)
		}
	}
	return got
}

func TestGoLeanDocCommentParseText(t *testing.T) {
	var cases []goleanTextFixture
	data, err := os.ReadFile(os.Getenv("GOLEAN_DOC_COMMENT_PARSE_TEXT_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for i, test := range cases {
		if got := observeGoLeanParseText(t, test); !reflect.DeepEqual(got, test.Want) {
			t.Fatalf("case %d %+v: got %+v, want %+v", i, test, got, test.Want)
		}
	}
	t.Logf("%d pinned parseText cases", len(cases))
}
