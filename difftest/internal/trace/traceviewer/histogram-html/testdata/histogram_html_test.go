package traceviewer

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
	"time"
)

func TestGoLeanHistogramHTML(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_TRACEVIEWER_HISTOGRAM_HTML_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Present, Count, Minimum, Maximum int
		Buckets                          []int
		Digest                           [32]byte
		Links                            [][2]int64
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		var h *TimeHistogram
		if tc.Present != 0 {
			h = &TimeHistogram{Count: tc.Count, Buckets: tc.Buckets, MinBucket: tc.Minimum, MaxBucket: tc.Maximum}
		}
		var links [][2]int64
		html := h.ToHTML(func(lo, hi time.Duration) string {
			links = append(links, [2]int64{int64(lo), int64(hi)})
			return fmt.Sprintf("\"/window?low=%d&high=%d\"", lo, hi)
		})
		if got := sha256.Sum256([]byte(html)); got != tc.Digest || !slices.Equal(links, tc.Links) {
			t.Fatalf("case %d: unexpected HTML %q or links %v, want digest %x and links %v", i, html, links, tc.Digest, tc.Links)
		}
	}
}
