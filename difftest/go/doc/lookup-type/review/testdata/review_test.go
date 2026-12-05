package doc

import "testing"

func TestGoLeanLookupTypeReview(t *testing.T) {
	var absent *reader
	if absent.lookupType("") != nil || absent.lookupType("_") != nil {
		t.Fatal("anonymous names should return before accessing the receiver")
	}
	r := &reader{types: map[string]*namedType{"nil-entry": nil}}
	if got := r.lookupType("nil-entry"); got != nil || r.types["nil-entry"] != nil {
		t.Fatal("present nil entry was replaced")
	}

	alias := r.types
	key := "T\x00\xff"
	value := r.lookupType(key)
	if value == nil || value.name != key || value.decl != nil ||
		value.embedded == nil || value.funcs == nil || value.methods == nil ||
		alias[key] != value || r.lookupType(key) != value {
		t.Fatalf("new type did not initialize members or preserve identity: %+v", value)
	}
	defer func() {
		if recover() == nil {
			t.Fatal("missing entry on a nil type map did not panic")
		}
	}()
	new(reader).lookupType("T")
}
