package runtime

import "unsafe"

type GoLeanHistogramExportResult struct {
	Panicked, HistReused, CountsReused bool
	Scalar                             uint64
	BucketLength                       int
	Counts                             []uint64
}

func GoLeanHistogramExport(mode int, histogramKind, hasPointer bool, priorLength, bucketLength, selected int, count, scalar uint64) (result GoLeanHistogramExportResult) {
	var value metricValue
	value.scalar = scalar
	if histogramKind {
		value.kind = metricKindFloat64Histogram
	}
	prior := new(metricFloat64Histogram)
	if priorLength >= 0 {
		prior.counts = make([]uint64, priorLength)
		for i := range prior.counts {
			prior.counts[i] = 9
		}
	}
	oldCounts := prior.counts
	if hasPointer {
		value.pointer = unsafe.Pointer(prior)
	}
	buckets := make([]float64, bucketLength)
	func() {
		defer func() { result.Panicked = recover() != nil }()
		if mode == 0 {
			hist := value.float64HistOrInit(buckets)
			if value.pointer != unsafe.Pointer(hist) {
				panic("histogram return not published")
			}
			return
		}
		metricsLock()
		initMetrics()
		metricsUnlock()
		buckets = timeHistBuckets
		observed := func(i int) uint64 {
			if selected == -2 {
				return count + uint64(i)
			}
			if selected == i {
				return count
			}
			return 0
		}
		var h timeHistogram
		h.underflow.Store(observed(0))
		for i := range h.counts {
			h.counts[i].Store(observed(i + 1))
		}
		h.overflow.Store(observed(len(h.counts) + 1))
		h.write(&value)
	}()
	if value.kind != metricKindFloat64Histogram || value.pointer == nil {
		panic("histogram not published after operation")
	}
	hist := (*metricFloat64Histogram)(value.pointer)
	if len(hist.buckets) != len(buckets) || unsafe.SliceData(hist.buckets) != unsafe.SliceData(buckets) {
		panic("wrong bucket header or backing array")
	}
	result.HistReused = hist == prior
	result.CountsReused = result.HistReused && len(oldCounts) != 0 && unsafe.SliceData(hist.counts) == unsafe.SliceData(oldCounts)
	result.Scalar = value.scalar
	result.BucketLength = len(hist.buckets)
	result.Counts = hist.counts
	return
}
