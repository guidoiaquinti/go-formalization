package runtime

func GoLeanRoundupsize(size uintptr, noscan bool) uintptr { return roundupsize(size, noscan) }
func GoLeanNextslicecap(request, capacity int) int        { return nextslicecap(request, capacity) }
