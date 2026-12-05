package gob

import (
	"maps"
	"testing"
)

func TestGoLeanReviewGobEncoderSafeString(t *testing.T) {
	desc := &gobEncoderType{CommonType{Name: "x\x00\xff", Id: -8}}
	for _, seen := range []map[typeId]bool{
		nil,
		{-8: true, -1: false},
		{-8: false, -1: true},
		{-1: false},
	} {
		before := maps.Clone(seen)
		if got := desc.safeString(seen); got != "x\x00\xff" || !maps.Equal(seen, before) {
			t.Fatalf("display = %q and seen = %v, want the raw name and %v", got, seen, before)
		}
	}
	if desc.Id != -8 || desc.Name != "x\x00\xff" {
		t.Fatal("safeString changed the descriptor")
	}
}
