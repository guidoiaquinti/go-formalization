package strconv

func GoLeanBsearch[S ~[]E, E ~uint16 | ~uint32](values S, target E) (int, bool) {
	return bsearch(values, target)
}
