package gob

import "testing"

func TestGoLeanReviewSliceInit(t *testing.T) {
	typeLock.Lock()
	defer typeLock.Unlock()
	original := idToTypeSlice
	defer func() { idToTypeSlice = original }()
	// Reserve the ambient registry backing by forcing the fixture's first
	// registration to allocate a private extension.
	idToTypeSlice = original[:len(original):len(original)]
	first := typeId(len(original))

	parent := newSliceType("parent")
	element := newSliceType("element")
	parent.init(element)
	if parent.Id != first || element.Id != first+1 || parent.Elem != element.Id ||
		idToTypeSlice[first] != parent || idToTypeSlice[first+1] != element || len(idToTypeSlice) != len(original)+2 {
		t.Fatalf("distinct allocation: parent %d, element %d, link %d, registry %d",
			parent.Id, element.Id, parent.Elem, len(idToTypeSlice))
	}

	self := newSliceType("self")
	self.init(self)
	if self.Id != first+2 || self.Elem != self.Id || self.Name != "self" ||
		idToTypeSlice[self.Id] != self || len(idToTypeSlice) != len(original)+3 {
		t.Fatalf("fresh self-reference: descriptor %+v, registry %d", self, len(idToTypeSlice))
	}
	self.init(element)
	if self.Id != first+2 || self.Elem != element.Id || len(idToTypeSlice) != len(original)+3 {
		t.Fatalf("registered reinitialization: descriptor %+v, registry %d", self, len(idToTypeSlice))
	}
}
