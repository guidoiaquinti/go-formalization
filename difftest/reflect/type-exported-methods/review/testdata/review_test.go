package reflect_test

import (
	"reflect"
	"slices"
	"testing"
)

type exportedReview struct{}

func (exportedReview) hidden()     {}
func (*exportedReview) Public()    {}
func (*exportedReview) concealed() {}

type exportedReviewEmbed struct{ *exportedReview }

func TestGoLeanReviewTypeExportedMethods(t *testing.T) {
	cases := []struct {
		typ      reflect.Type
		uncommon bool
		total    int
		want     []string
	}{
		{reflect.TypeFor[struct{ X bool }](), false, 0, nil},
		{reflect.TypeFor[exportedReview](), true, 1, nil},
		{reflect.TypeFor[*exportedReview](), true, 3, []string{"Public"}},
		{reflect.TypeFor[exportedReviewEmbed](), true, 3, []string{"Public"}},
	}
	var empty, fullCapacity, copied int
	for _, c := range cases {
		present, nilResult, aliases, capacity, table, names, positions := reflect.GoLeanRtypeExportedMethods(c.typ)
		n := len(c.want)
		if present != c.uncommon || len(table) != c.total || nilResult != (n == 0) ||
			capacity != n || !slices.Equal(names, c.want) || aliases != (n > 0) ||
			(n > 0 && !slices.Equal(positions, []int{1})) {
			t.Fatalf("%v: uncommon=%v nil=%v aliases=%v cap=%d all=%v exported=%v positions=%v",
				c.typ, present, nilResult, aliases, capacity, table, names, positions)
		}
		if present && nilResult {
			empty++
		}
		if aliases && capacity != len(table) {
			fullCapacity++
		}
		if aliases {
			copied++
		}
	}
	if empty != 1 || fullCapacity != 2 || copied != 2 {
		t.Fatalf("mutation differences: empty=%d full-capacity=%d copied=%d", empty, fullCapacity, copied)
	}
	t.Logf("%d cases passed; zero-count nonnil rejected on %d, full-table capacity on %d, copying on %d", len(cases), empty, fullCapacity, copied)
}
