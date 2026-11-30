package runtime

import "unsafe"

func GoLeanHistogramNilBuckets(reuse bool) bool {
	prior := &metricFloat64Histogram{counts: []uint64{7, 19}, buckets: []float64{0, 1, 2}}
	oldCounts := prior.counts
	value := metricValue{pointer: unsafe.Pointer(prior), scalar: 43}
	if reuse {
		value.kind = metricKindFloat64Histogram
	}
	panicked := func() (panicked bool) {
		defer func() { panicked = recover() != nil }()
		value.float64HistOrInit(nil)
		return
	}()
	if !panicked || value.kind != metricKindFloat64Histogram || value.pointer == nil || value.scalar != 43 {
		return false
	}
	hist := (*metricFloat64Histogram)(value.pointer)
	if (hist == prior) != reuse || hist.buckets != nil {
		return false
	}
	if reuse {
		if len(hist.counts) != 2 || &hist.counts[0] != &oldCounts[0] || hist.counts[1] != 19 {
			return false
		}
	} else if hist.counts != nil {
		return false
	}
	return true
}
