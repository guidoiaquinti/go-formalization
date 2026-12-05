package types

import "testing"

func TestGoLeanNewContext(t *testing.T) {
	first, second := NewContext(), NewContext()
	if first == nil || second == nil || first == second {
		t.Fatal("NewContext did not return distinct non-nil contexts")
	}
	state := func(name string, ctxt *Context, entries, nextID, origins int) {
		t.Helper()
		if !ctxt.mu.TryLock() {
			t.Fatalf("%s: context initially locked", name)
		}
		ctxt.mu.Unlock()
		if ctxt.typeMap == nil || ctxt.originIDs == nil ||
			len(ctxt.typeMap) != entries || ctxt.nextID != nextID || len(ctxt.originIDs) != origins {
			t.Fatalf("%s: got typeMap=%v nextID=%d originIDs=%v", name, ctxt.typeMap, ctxt.nextID, ctxt.originIDs)
		}
	}
	state("first before mutation", first, 0, 0, 0)
	state("second before mutation", second, 0, 0, 0)
	first.typeMap["sentinel"] = nil
	first.originIDs[Typ[Int]] = 5
	first.nextID = 7
	state("first after mutation", first, 1, 7, 1)
	state("second after first mutated", second, 0, 0, 0)
}
