package doc

import (
	"go/ast"
	"reflect"
	"testing"
)

func TestGoLeanReadNotesReview(t *testing.T) {
	previous := &Note{UID: "previous", Body: "old"}
	notes := map[string][]*Note{"TODO": {previous}}
	r := &reader{notes: notes}
	last := &ast.Comment{Slash: 73, Text: "// final"}
	r.readNotes([]*ast.CommentGroup{
		{List: []*ast.Comment{
			{Slash: 3, Text: "// ordinary TODO(x): ignored"},
			{Slash: 40, Text: "// TODO(a): first"},
			{Slash: 57, Text: "// TODO(b): second"},
			last,
		}},
		{List: []*ast.Comment{{Slash: 90, Text: "// ordinary tail"}}},
	})
	want := []*Note{
		previous,
		{Pos: 40, End: (&ast.Comment{Slash: 40, Text: "// TODO(a): first"}).End(), UID: "a", Body: "first\n"},
		{Pos: 57, End: last.End(), UID: "b", Body: "second\nfinal\n"},
	}
	if got := notes["TODO"]; !reflect.DeepEqual(got, want) || got[0] != previous {
		t.Fatalf("readNotes returned %+v, want %+v", got, want)
	}

	defer func() {
		if recover() == nil || len(notes["TODO"]) != 4 || notes["TODO"][3].UID != "c" {
			t.Fatalf("expected a nil group panic after retaining earlier notes: %+v", notes)
		}
	}()
	r.readNotes([]*ast.CommentGroup{
		{List: []*ast.Comment{{Text: "// TODO(c): retained"}}},
		nil,
	})
}
