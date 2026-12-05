package doc

import (
	"go/ast"
	"runtime"
	"testing"
)

func TestGoLeanLookupTypeParamReview(t *testing.T) {
	first := &ast.Ident{Name: "T", NamePos: 3}
	second := &ast.Ident{Name: "T", NamePos: 11}
	raw := &ast.Ident{Name: "\xff"}
	replacement := &ast.Ident{Name: "\ufffd"}
	field := func(names ...*ast.Ident) *ast.Field { return &ast.Field{Names: names} }
	list := func(fields ...*ast.Field) *ast.FieldList { return &ast.FieldList{List: fields} }

	for _, tc := range []struct {
		label  string
		name   string
		fields *ast.FieldList
		want   *ast.Ident
		panic  bool
	}{
		{"nil list", "T", nil, nil, false},
		{"empty fields", "T", list(field()), nil, false},
		{"first pointer within field", "T", list(field(first, second)), first, false},
		{"first pointer across fields", "T", list(field(first), field(second)), first, false},
		{"unreached nil field", "T", list(field(first), nil), first, false},
		{"unreached nil identifier", "T", list(field(first, nil)), first, false},
		{"reached nil field", "T", list(nil, field(first)), nil, true},
		{"reached nil identifier", "T", list(field(nil, first)), nil, true},
		{"raw name equality", "\xff", list(field(replacement, raw)), raw, false},
		{"case-sensitive miss", "t", list(field(first)), nil, false},
	} {
		t.Run(tc.label, func(t *testing.T) {
			var value any
			var got *ast.Ident
			func() {
				defer func() { value = recover() }()
				got = lookupTypeParam(tc.name, tc.fields)
			}()
			_, runtimePanic := value.(runtime.Error)
			if got != tc.want || runtimePanic != tc.panic || (value != nil && !runtimePanic) {
				t.Fatalf("got pointer %p and panic %v, want pointer %p and runtime panic %v", got, value, tc.want, tc.panic)
			}
		})
	}
}
