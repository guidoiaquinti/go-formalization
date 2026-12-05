package maps

import "testing"

type reviewPrivateMap map[int]int

func TestGoLeanReviewPrivateClone(t *testing.T) {
	t.Run("typed nil", func(t *testing.T) {
		var source reviewPrivateMap
		defer func() {
			if recover() == nil {
				t.Error("direct clone of a typed nil map did not panic")
			}
		}()
		_ = clone(source)
	})
	for _, size := range []int{0, 3, 1024} {
		source := make(reviewPrivateMap, size)
		for i := range size {
			source[i] = -3 * i
		}
		got := clone(source)
		copied, ok := got.(reviewPrivateMap)
		if !ok || copied == nil || len(copied) != size {
			t.Fatalf("clone of %d entries returned %T with %d entries", size, got, len(copied))
		}
		for i := range size {
			if v, present := copied[i]; !present || v != -3*i {
				t.Fatalf("clone of %d entries has (%d, %t) at key %d, want %d", size, v, present, i, -3*i)
			}
		}
		copied[-1] = -19
		if _, aliased := source[-1]; aliased {
			t.Fatal("writing clone changed source membership")
		}
		source[-2] = 28
		if _, aliased := copied[-2]; aliased {
			t.Fatal("writing source changed clone membership")
		}
		if size > 0 {
			delete(copied, 0)
			if v, present := source[0]; !present || v != 0 {
				t.Fatal("deleting an existing clone entry changed the original")
			}
		}
	}
	t.Log("three typed nonnil map cases and one typed nil case passed")
}
