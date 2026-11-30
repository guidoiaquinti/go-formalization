package types

import (
	"slices"
	"testing"
)

func TestGoLeanSelectionIndexAlias(t *testing.T) {
	sharesBacking := func(index func(*Selection) []int) bool {
		indexes := []int{1, -4, 1}
		sel := &Selection{index: indexes}
		exposed := index(sel)
		exposed[0] = 7
		return indexes[0] == 7 && index(sel)[0] == 7
	}
	if !sharesBacking((*Selection).Index) {
		t.Fatal("Selection.Index does not expose stored backing")
	}
	if sharesBacking(func(s *Selection) []int { return slices.Clone(s.Index()) }) {
		t.Fatal("copied slice passed backing-mutation control")
	}
}
