package draw

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestGoLeanReviewSqDiff(t *testing.T) {
	cases := []struct {
		x, y int32
		want uint32
	}{
		{2, 0, 1},
		{0, 3, 2},
		{65535, 0, 1073709056},
		{0, 65535, 1073709056},
		{65535, 65534, 0},
		{65536, 0, 0},
		{65537, 0, 32768},
		{-2147483648, 2147483647, 0},
	}
	var rows strings.Builder
	noWrap, wrongShift := 0, 0
	for _, c := range cases {
		if got := sqDiff(c.x, c.y); got != c.want {
			t.Fatalf("sqDiff(%d, %d) = %d, want %d", c.x, c.y, got, c.want)
		}
		delta := uint64(int64(c.x) - int64(c.y))
		square := delta * delta
		if square/4 != uint64(c.want) {
			noWrap++
		}
		if uint32(square)>>1 != c.want {
			wrongShift++
		}
		fmt.Fprintf(&rows, "1 %d %d|%d\n", c.x, c.y, c.want)
	}
	if noWrap != 3 || wrongShift != 5 {
		t.Fatalf("mutant mismatch counts: no wrap=%d, wrong shift=%d", noWrap, wrongShift)
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REVIEW_DRAW_SQDIFF"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
