package doc

import (
	"go/ast"
	"reflect"
	"testing"
)

func TestGoLeanReadNoteReview(t *testing.T) {
	previous := &Note{UID: "previous", Body: "old"}
	notes := map[string][]*Note{"TODO": {previous}}
	r := &reader{notes: notes}
	last := &ast.Comment{Slash: 40, Text: "// next"}
	r.readNote([]*ast.Comment{{Slash: 3, Text: "// TODO(id):  first\tword"}, last})
	want := &Note{Pos: 3, End: last.End(), UID: "id", Body: "first word\nnext\n"}
	if got := notes["TODO"]; len(got) != 2 || got[0] != previous || !reflect.DeepEqual(got[1], want) {
		t.Fatalf("readNote returned %+v, want old note followed by %+v", got, want)
	}

	r.readNote([]*ast.Comment{{Text: "// leading BUG(x): ignored"}})
	if len(notes) != 1 {
		t.Fatalf("matched a marker after ordinary text: %+v", notes)
	}

	defer func() {
		if recover() == nil {
			t.Fatal("writing a matched note into a nil map did not panic")
		}
	}()
	new(reader).readNote([]*ast.Comment{{Text: "// BUG(x): present"}})
}
