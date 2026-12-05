package traceviewer

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestGoLeanHistogramBuckets(t *testing.T) {
	t.Run("bucket-zero-display-order", replayBucketZeroDisplayOrder)
	data, err := os.ReadFile(os.Getenv("GOLEAN_TRACEVIEWER_HISTOGRAM_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		First, Second, Boundary         int64
		Bucket, Count, Minimum, Maximum int
		Buckets                         []int
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		var h TimeHistogram
		h.Add(time.Duration(tc.First))
		h.Add(time.Duration(tc.Second))
		if h.Count != tc.Count || h.MinBucket != tc.Minimum || h.MaxBucket != tc.Maximum ||
			len(h.Buckets) < len(tc.Buckets) || !slices.Equal(h.Buckets[:len(tc.Buckets)], tc.Buckets) {
			t.Fatalf("case %d: unexpected histogram %+v, want %+v", i, h, tc)
		}
		for _, count := range h.Buckets[len(tc.Buckets):] {
			if count != 0 {
				t.Fatalf("case %d: unused buckets not zero", i)
			}
		}
		if got := h.BucketMin(tc.Bucket); int64(got) != tc.Boundary {
			t.Fatalf("case %d bucket %d: minimum %d, want %d", i, tc.Bucket, got, tc.Boundary)
		}
	}
}

// A histogram should display the same populated buckets for either insertion
// order. The pinned behavior hides bucket zero when it is inserted first.
func replayBucketZeroDisplayOrder(t *testing.T) {
	url := func(_, _ time.Duration) string { return "'/sample'" }
	var firstZero, lastZero TimeHistogram
	firstZero.Add(time.Nanosecond)
	firstZero.Add(time.Microsecond)
	lastZero.Add(time.Microsecond)
	lastZero.Add(time.Nanosecond)
	firstShown := strings.Contains(string(firstZero.ToHTML(url)), ">1ns</a>")
	lastShown := strings.Contains(string(lastZero.ToHTML(url)), ">1ns</a>")
	if firstZero.Count != 2 || lastZero.Count != 2 || firstZero.Buckets[0] != 1 || lastZero.Buckets[0] != 1 ||
		firstZero.MinBucket == 0 || lastZero.MinBucket != 0 || firstShown || !lastShown {
		t.Fatalf("bucket-zero display witness changed: first=(%+v, shown=%t), last=(%+v, shown=%t)",
			firstZero, firstShown, lastZero, lastShown)
	}
	t.Logf("both orders count one sample in bucket zero, but only the reverse order displays it (minima %d and %d)",
		firstZero.MinBucket, lastZero.MinBucket)
}
