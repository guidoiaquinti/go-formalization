package gob

import "testing"

func TestGoLeanNewGobEncoderTypeReview(t *testing.T) {
	typeLock.Lock()
	defer typeLock.Unlock()
	saved := idToTypeSlice
	defer func() { idToTypeSlice = saved }()

	idToTypeSlice = nil
	zero := newGobEncoderType("")
	one := newGobEncoderType("")
	if zero == one || zero.Name != "" || one.Name != "" ||
		zero.Id != 0 || one.Id != 1 || len(idToTypeSlice) != 2 ||
		idToTypeSlice[0] != zero || idToTypeSlice[1] != one {
		t.Fatal("empty registry or repeated empty name changed ID or identity")
	}

	const raw = "前\x00\xff"
	for _, capacity := range []int{2, 4} {
		prefix := &CommonType{Name: "original", Id: 57}
		idToTypeSlice = make([]gobType, 2, capacity)
		idToTypeSlice[0] = prefix
		first := newGobEncoderType(raw)
		second := newGobEncoderType(raw)
		if first == second || first.Name != raw || second.Name != raw ||
			first.Id != 2 || second.Id != 3 || len(idToTypeSlice) != 4 ||
			idToTypeSlice[0] != prefix || idToTypeSlice[1] != nil ||
			idToTypeSlice[2] != first || idToTypeSlice[3] != second {
			t.Fatalf("capacity %d: unexpected registry shape, ID or descriptor identity", capacity)
		}
		first.Name = "changed"
		if idToTypeSlice[2].name() != "changed" || second.Name != raw || prefix.Name != "original" {
			t.Fatalf("capacity %d: wrong stored pointer or shared live descriptor", capacity)
		}
	}
	t.Log("six independent constructor calls checked")
}
