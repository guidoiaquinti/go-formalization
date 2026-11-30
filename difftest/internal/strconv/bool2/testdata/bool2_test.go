package strconv_test

import (
	"internal/strconv"
	"testing"
)

func TestGoLeanBool2(t *testing.T) {
	type signed int
	type unsigned32 uint32
	type unsigned64 uint64
	for want, value := range []bool{false, true} {
		got := []uint64{
			uint64(strconv.GoLeanBool2[int](value)),
			uint64(strconv.GoLeanBool2[uint32](value)),
			strconv.GoLeanBool2[uint64](value),
			uint64(strconv.GoLeanBool2[signed](value)),
			uint64(strconv.GoLeanBool2[unsigned32](value)),
			uint64(strconv.GoLeanBool2[unsigned64](value)),
		}
		for i, result := range got {
			if result != uint64(want) {
				t.Errorf("type index %d, input %t: got %d, want %d", i, value, result, want)
			}
		}
	}
}
