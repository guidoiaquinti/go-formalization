package ring

import (
	"slices"
	"testing"
)

func TestGoLeanRingDoReview(t *testing.T) {
	marker := new(int)
	lazy := &Ring{Value: 17}
	var lazyCalls []int
	func() {
		defer func() {
			if got := recover(); got != marker {
				t.Fatalf("first callback panic = %v, want the original marker", got)
			}
		}()
		lazy.Do(func(value any) {
			lazyCalls = append(lazyCalls, value.(int))
			panic(marker)
		})
	}()
	if !slices.Equal(lazyCalls, []int{17}) || lazy.next != nil || lazy.prev != nil {
		t.Fatalf("first callback must precede lazy initialization: got calls %v", lazyCalls)
	}

	r := New(3)
	r.Value, r.next.Value, r.prev.Value = 7, 11, 13
	var forward []int
	func() {
		defer func() {
			if got := recover(); got != marker {
				t.Fatalf("second callback panic = %v, want the original marker", got)
			}
		}()
		r.Do(func(value any) {
			forward = append(forward, value.(int))
			if len(forward) == 2 {
				panic(marker)
			}
		})
	}()
	if !slices.Equal(forward, []int{7, 11}) {
		t.Fatalf("forward visitation before panic = %v, want [7 11]", forward)
	}
}
