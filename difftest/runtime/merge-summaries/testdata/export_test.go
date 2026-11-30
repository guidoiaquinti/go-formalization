package runtime

func GoLeanMergeSummariesProfile() uint { return logMaxPackedValue }

func GoLeanMergeSummaries(words []uint64, shift uint64) uint64 {
	sums := make([]pallocSum, len(words))
	for i, word := range words {
		sums[i] = pallocSum(word)
	}
	return uint64(mergeSummaries(sums, uint(shift)))
}
