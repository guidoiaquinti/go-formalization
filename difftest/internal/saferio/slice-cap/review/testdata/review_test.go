package saferio

import "testing"

func TestGoLeanReviewSliceCap(t *testing.T) {
	cases := []struct {
		size, count uint64
		got, want   int
	}{
		{0, 3_500_000, SliceCap[struct{}](3_500_000), 3_500_000},
		{1, 23, SliceCap[byte](23), 23},
		{3, 3_500_000, SliceCap[[3]byte](3_500_000), 3_495_253},
		{8, 1_310_721, SliceCap[[8]byte](1_310_721), 1_310_720},
	}
	for _, c := range cases {
		if c.got != c.want || SliceCapWithSize(c.size, c.count) != c.want {
			t.Fatalf("size %d count %d: generic got %d, want %d", c.size, c.count, c.got, c.want)
		}
	}
	sized := []struct {
		size, count uint64
		want        int
	}{
		{2, 12, 12},
		{1, 10_485_759, 10_485_759},
		{1, 10_485_760, 10_485_760},
		{1, 10_485_761, 10_485_760},
		{10_485_761, 2, 1},
	}
	for _, c := range sized {
		if got := SliceCapWithSize(c.size, c.count); got != c.want {
			t.Fatalf("size %d count %d: sized got %d, want %d", c.size, c.count, got, c.want)
		}
	}
	t.Log("4 generic and 5 sized capacity cases passed")
}
