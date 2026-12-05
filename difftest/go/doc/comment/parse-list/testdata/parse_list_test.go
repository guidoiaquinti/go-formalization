package comment

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

type goleanListFixture struct {
	Mode   int
	Before bool
	Lines  []string
}

type goleanListItem struct {
	Number     string
	Paragraphs []string
}

type goleanListDefinition struct{ Text, URL string }

type goleanListOutcome struct {
	Panic, Before, Between bool
	Items                  []goleanListItem
	Definitions            []goleanListDefinition
	Index                  map[string]int
}

func observeGoLeanList(t *testing.T, f goleanListFixture) (out goleanListOutcome) {
	t.Helper()
	var d *parseDoc
	if f.Mode != 0 {
		d = &parseDoc{}
		if f.Mode != 2 {
			d.Doc = new(Doc)
		}
		if f.Mode != 3 {
			d.links = make(map[string]*LinkDef)
		}
	}
	defer func() {
		if recover() != nil {
			out.Panic = true
		}
		if d == nil {
			return
		}
		ids := make(map[*LinkDef]int)
		if d.Doc != nil {
			out.Definitions = make([]goleanListDefinition, len(d.Links))
			for i, def := range d.Links {
				if _, duplicate := ids[def]; def == nil || duplicate || def.Used {
					t.Fatalf("%+v: invalid or shared definition %v", f, def)
				}
				ids[def] = i
				out.Definitions[i] = goleanListDefinition{def.Text, def.URL}
			}
		}
		if d.links != nil {
			out.Index = make(map[string]int)
			for key, def := range d.links {
				id, ok := ids[def]
				if !ok {
					t.Fatalf("%+v: link definition map entry %q is not in the document", f, key)
				}
				out.Index[key] = id
			}
		}
	}()

	got := d.list(f.Lines, f.Before)
	if got == nil {
		t.Fatalf("%+v: expected a nonnil list", f)
	}
	out.Before, out.Between = got.ForceBlankBefore, got.ForceBlankBetween
	if got.Items != nil {
		out.Items = make([]goleanListItem, len(got.Items))
	}
	for i, item := range got.Items {
		result := goleanListItem{Number: item.Number}
		if item.Content != nil {
			result.Paragraphs = make([]string, len(item.Content))
		}
		for j, block := range item.Content {
			para, ok := block.(*Paragraph)
			if !ok || len(para.Text) != 1 {
				t.Fatalf("%+v: expected a plain paragraph, got %#v", f, block)
			}
			plain, ok := para.Text[0].(Plain)
			if !ok {
				t.Fatalf("%+v: expected Plain, got %#v", f, para.Text[0])
			}
			result.Paragraphs[j] = string(plain)
		}
		out.Items[i] = result
	}
	return out
}

func TestGoLeanDocCommentParseList(t *testing.T) {
	var cases []struct {
		Fixture goleanListFixture
		Want    goleanListOutcome
	}
	data, err := os.ReadFile(os.Getenv("GOLEAN_DOC_COMMENT_PARSE_LIST_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for i, test := range cases {
		if got := observeGoLeanList(t, test.Fixture); !reflect.DeepEqual(got, test.Want) {
			t.Fatalf("case %d %+v: got %+v, want %+v", i, test.Fixture, got, test.Want)
		}
	}
	t.Logf("%d pinned parseDoc.list cases", len(cases))
}
