package gob

import "testing"

func TestGoLeanReviewStructTypeString(t *testing.T) {
	typeLock.Lock()
	defer typeLock.Unlock()

	original := idToTypeSlice
	defer func() {
		clear(idToTypeSlice[len(original):])
		idToTypeSlice = original
	}()

	root, child := newStructType("Root"), newStructType("Child")
	child.Field = []fieldType{{Name: "Z", Id: tInt}}
	root.Field = []fieldType{{Name: "First", Id: child.Id}, {Name: "節", Id: child.Id}}
	const shared = "Root = struct { First Child = struct { Z int; }; 節 Child; }"
	for range 2 {
		if got := root.string(); got != shared {
			t.Fatalf("shared field display = %q, want %q", got, shared)
		}
	}

	root.Field = []fieldType{{Name: "First", Id: root.Id}}
	if got := root.string(); got != "Root = struct { First Root; }" {
		t.Fatalf("self-reference display = %q", got)
	}
	var absent *structType
	if got := absent.string(); got != "<nil>" {
		t.Fatalf("nil descriptor display = %q", got)
	}
}
