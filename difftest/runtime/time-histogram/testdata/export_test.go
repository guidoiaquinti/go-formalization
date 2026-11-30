package runtime

func GoLeanTimeHistogramBoundaries() (positive, negative float64, values []float64) {
	return float64Inf(), float64NegInf(), timeHistogramMetricsBuckets()
}

func GoLeanTimeHistogramRecord(d int64, before uint64) (index int, after uint64, changed int) {
	var h timeHistogram
	for i := range h.counts {
		h.counts[i].Store(before)
	}
	h.underflow.Store(before)
	h.overflow.Store(before)
	h.record(d)
	inspect := func(i int, value uint64) {
		if value != before {
			index, after = i, value
			changed++
		}
	}
	inspect(0, h.underflow.Load())
	for i := range h.counts {
		inspect(i+1, h.counts[i].Load())
	}
	inspect(len(h.counts)+1, h.overflow.Load())
	return
}
