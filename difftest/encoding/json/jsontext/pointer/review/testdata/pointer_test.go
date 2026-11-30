package jsontext

import (
	"slices"
	"testing"
)

func TestGoLeanPointerIndependent(t *testing.T) {
	t.Run("literalReceipts", func(t *testing.T) { testGoLeanPointer(t, 14) })
	t.Run("reenterIterator", testGoLeanPointerReentry)
}

func testGoLeanPointerReentry(t *testing.T) {
	rows := []struct {
		pointer Pointer
		stops   []int
		want    [][]string
	}{
		{"/a//b/", []int{1, 2, 0, 0}, [][]string{{"a"}, {"a", ""}, {"b", ""}, {}}},
		{"/a/b", []int{2, 0, 0}, [][]string{{"a", "b"}, {"b"}, {}}},
		{"/a/", []int{2, 0}, [][]string{{"a", ""}, {}}},
	}
	for _, r := range rows {
		seq := r.pointer.Tokens()
		for i, stop := range r.stops {
			var observed []string
			seq(func(token string) bool {
				observed = append(observed, token)
				return stop == 0 || len(observed) < stop
			})
			if !slices.Equal(observed, r.want[i]) {
				t.Fatalf("pointer %q call %d, stop %d: got %q, want %q", r.pointer, i, stop, observed, r.want[i])
			}
		}
	}
}
