package runtime_test

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func profileSlotsText(slots [32]uintptr) string {
	var result strings.Builder
	var digits [20]byte
	for i, v := range slots {
		if i > 0 {
			result.WriteByte(' ')
		}
		result.Write(strconv.AppendUint(digits[:0], uint64(v), 10))
	}
	return result.String()
}

func TestGoLeanProfileRecordCopy(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_PROFILE_COPY_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	decode := json.NewDecoder(f)
	for {
		var fixture struct {
			Size, Alloc, Free, Count, Cycles int64
			Stack                            []uintptr
			Alias                            bool
			Want                             string
		}
		err := decode.Decode(&fixture)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		mem := runtime.MemProfileRecord{AllocBytes: -17, FreeBytes: -17, AllocObjects: -17, FreeObjects: -17}
		block := runtime.BlockProfileRecord{Count: -19, Cycles: -19}
		for i := range mem.Stack0 {
			mem.Stack0[i], block.Stack0[i] = ^uintptr(0), ^uintptr(0)
		}
		memStack, blockStack := fixture.Stack, fixture.Stack
		if fixture.Alias {
			copy(mem.Stack0[1:], fixture.Stack)
			copy(block.Stack0[1:], fixture.Stack)
			end := 1 + len(fixture.Stack)
			memStack, blockStack = mem.Stack0[1:end], block.Stack0[1:end]
		}
		original := slices.Clone(fixture.Stack)
		runtime.GoLeanCopyMemProfile(&mem, fixture.Size, fixture.Alloc, fixture.Free, memStack)
		runtime.GoLeanCopyBlockProfile(&block, fixture.Count, fixture.Cycles, blockStack)
		if !slices.Equal(fixture.Stack, original) {
			t.Fatal("independent source stack was changed")
		}
		got := fmt.Sprintf("%d %d %d %d|%d %d|%s|%s",
			mem.AllocBytes, mem.FreeBytes, mem.AllocObjects, mem.FreeObjects, block.Count, block.Cycles,
			profileSlotsText(mem.Stack0), profileSlotsText(block.Stack0))
		if got != fixture.Want {
			t.Fatalf("stack length %d alias=%t: got %q, want %q", len(fixture.Stack), fixture.Alias, got, fixture.Want)
		}
	}
}
