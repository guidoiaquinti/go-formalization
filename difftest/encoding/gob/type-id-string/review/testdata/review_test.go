package gob

import "testing"

func TestGoLeanReviewTypeIDString(t *testing.T) {
	typeLock.Lock()
	defer typeLock.Unlock()

	original := idToTypeSlice
	defer func() {
		clear(idToTypeSlice[len(original):])
		idToTypeSlice = original
	}()

	empty := &CommonType{}
	setTypeId(empty)
	hole := typeId(len(idToTypeSlice))
	idToTypeSlice = append(idToTypeSlice, nil)
	array := newArrayType("<nil>")
	array.init(tInt.gobType(), 9)

	cases := []struct {
		id   typeId
		want string
	}{
		{empty.Id, ""},
		{array.Id, "[9]int"},
		{hole, "<nil>"},
		{0, "<nil>"},
		{-1, "<nil>"},
	}
	for _, c := range cases {
		if got := c.id.string(); got != c.want {
			t.Fatalf("type ID %d: display %q, want %q", c.id, got, c.want)
		}
	}
}
