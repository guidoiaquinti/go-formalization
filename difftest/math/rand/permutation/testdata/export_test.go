package rand

func GoLeanPermutationInspect(r *Rand) (Source, Source64, int64, int8) {
	return r.src, r.s64, r.readVal, r.readPos
}
