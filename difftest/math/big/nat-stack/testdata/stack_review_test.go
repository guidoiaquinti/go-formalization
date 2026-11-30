package big

import (
	"runtime"
	"runtime/debug"
	"slices"
	"sync"
	"testing"
)

func TestGoLeanStackReview(t *testing.T) {
	oldP := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(oldP)
	oldGC := debug.SetGCPercent(-1)
	defer debug.SetGCPercent(oldGC)
	defer func() { stackPool = sync.Pool{} }()
	setup := func(top int) *stackInner {
		return &stackInner{w: []Word{11, 12, 13, 14, 15, 16, 17, 18}[:top]}
	}
	t.Run("getStack", func(t *testing.T) {
		first, second := getStack(), getStack()
		if first == second || first.si != nil || second.si != nil {
			t.Fatal("expected distinct uninstalled wrappers")
		}
	})
	t.Run("getStackInner", func(t *testing.T) {
		stackPool = sync.Pool{}
		stackPool.Put((*stackInner)(nil))
		if miss := getStackInner(); miss == nil || miss.w != nil {
			t.Fatal("typed nil pool miss did not allocate empty inner")
		}
		hit := setup(0)
		stackPool.Put(hit)
		if got := getStackInner(); got != hit {
			t.Fatal("pooled identity was lost")
		}
	})
	t.Run("stackInner.free", func(t *testing.T) {
		stackPool = sync.Pool{}
		inner := setup(4)
		original := &inner.w[0]
		inner.free()
		if got := getStackInner(); got != inner || len(got.w) != 0 || cap(got.w) != 8 || &got.w[:1][0] != original {
			t.Fatal("released inner, zero length, or backing storage was lost")
		}
	})
	t.Run("stackInner.save", func(t *testing.T) {
		if mark := setup(4).save(); mark != 4 {
			t.Fatalf("saved mark %d, want active length 4", mark)
		}
	})
	t.Run("stackInner.restore", func(t *testing.T) {
		inner := setup(8)
		original := &inner.w[0]
		inner.restore(4)
		if len(inner.w) != 4 || cap(inner.w) != 8 || &inner.w[0] != original || inner.w[:8][7] != 18 {
			t.Fatal("restore changed backing or failed to shrink active window")
		}
	})
	t.Run("stackInner.nat", func(t *testing.T) {
		inner := setup(4)
		res := inner.nat(2)
		if len(inner.w) != 8 || len(res) != 2 || cap(res) != 2 || &res[0] != &inner.w[4] ||
			!slices.Equal(res, nat{0xfedcb, 16}) || inner.w[7] != 18 {
			t.Fatal("unexpected rounded allocation, exact window, or inner marker")
		}
	})
	t.Run("stack.free", func(t *testing.T) {
		stackPool = sync.Pool{}
		inner := setup(4)
		s := &stack{si: inner}
		s.free()
		if s.si != inner || getStackInner() != inner || len(inner.w) != 0 {
			t.Fatal("wrapper did not retain and release the same inner")
		}
		empty := getStack()
		empty.free()
		if empty.si != nil {
			t.Fatal("free installed a pristine wrapper")
		}
	})
	t.Run("stack.save", func(t *testing.T) {
		if getStack().save() != 0 || (&stack{si: setup(4)}).save() != 4 {
			t.Fatal("expected zero cold mark and actual installed mark")
		}
	})
	t.Run("stack.restore", func(t *testing.T) {
		empty := getStack()
		empty.restore(4)
		inner := setup(8)
		s := &stack{si: inner}
		s.restore(4)
		if empty.si != nil || s.si != inner || len(inner.w) != 4 || inner.w[:8][7] != 18 {
			t.Fatal("wrapper restore allocated storage or changed backing")
		}
	})
	t.Run("stack.nat", func(t *testing.T) {
		stackPool = sync.Pool{}
		hit := setup(0)
		stackPool.Put(hit)
		s := getStack()
		small := s.nat(4)
		if s.si != nil || !slices.Equal(small, nat{0xabcdef, 0, 0, 0}) {
			t.Fatal("cutoff four did not use local allocation")
		}
		large := s.nat(5)
		if s.si != hit || len(hit.w) != 8 || cap(large) != 5 || &large[0] != &hit.w[0] ||
			!slices.Equal(large, nat{0xfedcb, 12, 13, 14, 15}) {
			t.Fatal("cutoff five did not reuse the exact pooled window")
		}
	})
}
