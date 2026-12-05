package rand_test

import (
	"fmt"
	"testing"
)

func TestGoLeanReviewGlobalUint32(t *testing.T) {
	const word int64 = 0x7fffffff80000001
	for _, c := range []struct {
		mode int
		word int64
		want string
	}{
		{0, word, "panic:0"},
		{1, word, "4294967295:1"},
		{2, word, "4294967295:1"},
		{3, word, "panic:1"},
	} {
		if got := observeGlobalUint32(t, c.mode, c.word); got != c.want {
			t.Fatalf("mode=%d: Uint32 observation = %s, want %s", c.mode, got, c.want)
		}
	}
	if lowWord := fmt.Sprintf("%d:1", uint32(uint64(word)&0xffffffff)); lowWord == "4294967295:1" {
		t.Fatal("control did not distinguish low-word truncation")
	}
}
