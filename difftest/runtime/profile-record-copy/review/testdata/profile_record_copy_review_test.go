package runtime_test

import (
	"math"
	"runtime"
	"testing"
)

func TestGoLeanProfileRecordCopyReview(t *testing.T) {
	// Keep the embedded zero and following entries as raw PCs. Reusing the
	// destination then forces all previously populated tail slots to clear.
	var full [32]uintptr
	for i := range full {
		full[i] = ^uintptr(0) - uintptr(3*i)
	}
	full[1] = 0
	wantShort := [32]uintptr{full[0], full[1], full[2]}
	t.Run("memory", func(t *testing.T) {
		mem := runtime.MemProfileRecord{Stack0: full}
		runtime.GoLeanCopyMemProfile(&mem, -3, math.MinInt64, math.MaxInt64, mem.Stack0[:])
		if mem.Stack0 != full || mem.AllocObjects != math.MinInt64 || mem.FreeObjects != math.MaxInt64 ||
			mem.AllocBytes != math.MinInt64 || mem.FreeBytes != math.MinInt64+3 {
			t.Fatalf("full in-place copy: %+v", mem)
		}
		runtime.GoLeanCopyMemProfile(&mem, 0, 7, 11, mem.Stack0[:3])
		if mem.Stack0 != wantShort || mem.AllocObjects != 7 || mem.FreeObjects != 11 ||
			mem.AllocBytes != 0 || mem.FreeBytes != 0 {
			t.Fatalf("partial in-place copy: %+v", mem)
		}
	})
	t.Run("block", func(t *testing.T) {
		block := runtime.BlockProfileRecord{Stack0: full}
		runtime.GoLeanCopyBlockProfile(&block, math.MinInt64, math.MaxInt64, block.Stack0[:])
		if block.Stack0 != full || block.Count != math.MinInt64 || block.Cycles != math.MaxInt64 {
			t.Fatalf("full in-place copy: %+v", block)
		}
		runtime.GoLeanCopyBlockProfile(&block, 11, -7, block.Stack0[:3])
		if block.Stack0 != wantShort || block.Count != 11 || block.Cycles != -7 {
			t.Fatalf("partial in-place copy: %+v", block)
		}
	})
}
