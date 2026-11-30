package jsonflags

import (
	"encoding/json/internal"
	"testing"
)

type optionMarker interface {
	JSONOptions(internal.NotForPublicUse)
}

var _ optionMarker = Bools(0)

type rejectingMarker Bools

func (f rejectingMarker) JSONOptions(internal.NotForPublicUse) {
	if Bools(f) != 0 {
		panic("rejected nonzero option word")
	}
}

func markerPanics(option optionMarker) (panicked bool) {
	defer func() { panicked = recover() != nil }()
	option.JSONOptions(internal.NotForPublicUse{})
	return
}

func TestGoLeanJSONOptionsMarker(t *testing.T) {
	words := []Bools{0, 1, 2, 3, 1 << 63, ^Bools(0)}
	var rejected int
	for _, word := range words {
		if markerPanics(word) {
			t.Fatalf("Bools(%#x) marker panicked", word)
		}
		if markerPanics(rejectingMarker(word)) {
			rejected++
		}
	}
	if rejected != 5 {
		t.Fatalf("rejecting marker diverged in %d fixtures, want 5", rejected)
	}
	t.Logf("marker accepts all %d fixture words; rejecting mutant differs on %d", len(words), rejected)
}
