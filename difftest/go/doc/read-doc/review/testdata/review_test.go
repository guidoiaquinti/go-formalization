package doc

import (
	"go/ast"
	"testing"
)

func TestGoLeanReadDocReview(t *testing.T) {
	r := new(reader)
	first := &ast.CommentGroup{List: []*ast.Comment{{Text: "// first\xff"}}}
	second := &ast.CommentGroup{List: []*ast.Comment{{Text: "// second"}}}
	r.readDoc(nil)
	if r.doc != "" {
		t.Fatalf("nil comment changed empty doc to %q", r.doc)
	}
	r.readDoc(first)
	r.readDoc(second)
	if r.doc != "first\xff\n\nsecond\n" {
		t.Fatalf("combined doc = %q", r.doc)
	}
	r.readDoc(nil)
	if r.doc != "first\xff\n\nsecond\n\n" {
		t.Fatalf("doc with empty continuation = %q", r.doc)
	}
	defer func() {
		if recover() == nil || r.doc != "first\xff\n\nsecond\n\n" {
			t.Fatalf("expected comment panic before updating doc, got %q", r.doc)
		}
	}()
	r.readDoc(&ast.CommentGroup{List: []*ast.Comment{nil}})
}
