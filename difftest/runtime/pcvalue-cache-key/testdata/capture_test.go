package runtime

func GoLeanPCValueCacheKey(pc uintptr) uintptr {
	return pcvalueCacheKey(pc)
}
