package reflect_test

import (
	"reflect"
	"slices"
	"testing"
)

func TestGoLeanReviewAppendVarint(t *testing.T) {
	// 0xC181 has base-128 groups 1, 3 and 3, least significant first.
	wantOutput := []byte{0x11, 0x81, 0x83, 0x03}
	for _, c := range []struct {
		spare    int
		original []byte
	}{
		{0, []byte{0x44, 0x11, 0x22, 0x33, 0x55, 0x66}},
		{1, []byte{0x44, 0x11, 0x81, 0x33, 0x55, 0x66}},
		{2, []byte{0x44, 0x11, 0x81, 0x83, 0x55, 0x66}},
		{3, []byte{0x44, 0x11, 0x81, 0x83, 0x03, 0x66}},
		{4, []byte{0x44, 0x11, 0x81, 0x83, 0x03, 0x66}},
	} {
		backing := []byte{0x44, 0x11, 0x22, 0x33, 0x55, 0x66}
		got := reflect.GoLeanAppendVarint(backing[1:2:2+c.spare], 0xc181)
		reused := &got[0] == &backing[1]
		if !slices.Equal(got, wantOutput) || !slices.Equal(backing, c.original) || reused != (c.spare >= 3) {
			t.Fatalf("spare %d: output %x, backing %x, reused %t", c.spare, got, backing, reused)
		}
	}
	t.Log("5 cases passed; preallocating on short capacity loses the original writes in two cases")
}
