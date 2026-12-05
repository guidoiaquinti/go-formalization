package runtime

type GoLeanTextRange struct {
	Low, High uintptr
}

func GoLeanModuleTextRanges() []GoLeanTextRange {
	var bounds []GoLeanTextRange
	for md := &firstmoduledata; md != nil; md = md.next {
		bounds = append(bounds, GoLeanTextRange{md.minpc, md.maxpc})
	}
	return bounds
}

func GoLeanFindModuleData(pc uintptr) int {
	got := findmoduledatap(pc)
	if got == nil {
		return 0
	}
	index := 1
	for md := &firstmoduledata; md != nil; md = md.next {
		if got == md {
			return index
		}
		index++
	}
	return -1
}
