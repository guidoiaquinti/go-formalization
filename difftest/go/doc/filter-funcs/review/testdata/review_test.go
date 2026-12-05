package doc

import (
	"slices"
	"testing"
)

func TestGoLeanFilterFuncsReview(t *testing.T) {
	t.Run("stable alias", func(t *testing.T) {
		skip, first, second, spare := &Func{Name: "skip"}, &Func{Name: "same"}, &Func{Name: "same"}, &Func{Name: "spare"}
		cells := []*Func{skip, first, second, spare}
		var visits []string
		got := filterFuncs(cells[:3], func(name string) bool {
			visits = append(visits, name)
			return len(visits) > 1
		})
		if !slices.Equal(visits, []string{"skip", "same", "same"}) ||
			!slices.Equal(got, []*Func{first, second}) ||
			cap(got) != cap(cells) || &got[0] != &cells[0] ||
			!slices.Equal(cells, []*Func{first, second, second, spare}) {
			t.Fatalf("unexpected traversal or slice: %v, %v, %v", visits, got, cells)
		}
	})
	t.Run("reached nil", func(t *testing.T) {
		skip, keep := &Func{Name: "skip"}, &Func{Name: "keep"}
		cells := []*Func{skip, keep, nil}
		calls := 0
		defer func() {
			if recover() == nil || cells[0] != keep || calls != 2 {
				t.Fatalf("expected a nil field panic after compaction and two calls, got %v and %d", cells, calls)
			}
		}()
		filterFuncs(cells, func(name string) bool {
			calls++
			return name == "keep"
		})
	})
	t.Run("nil callback empty", func(t *testing.T) {
		if got := filterFuncs(nil, nil); got != nil {
			t.Fatalf("nil slice gave %#v", got)
		}
		if got := filterFuncs(make([]*Func, 0), nil); got == nil {
			t.Fatal("allocated empty slice became nil")
		}
	})
}
